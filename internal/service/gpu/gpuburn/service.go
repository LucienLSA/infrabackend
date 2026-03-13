package gpuburn

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/gpu/gpuburn"
	"aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/config"
	tasksrepo "aidoc-backend/internal/repo/tasks"
	tasksvc "aidoc-backend/internal/service/tasks"
	emb "aidoc-backend/resources/remote-scripts/gpu_stress_tools"
)

// Service 通过通用任务执行器调度 GPU Burn。
type Service struct {
	tasks *tasksvc.Service
	cfg   config.SSHConfig
}

// NewService 创建服务。
func NewService(tasksSvc *tasksvc.Service, cfg config.SSHConfig) *Service {
	return &Service{tasks: tasksSvc, cfg: cfg}
}

// Start 将 Burn 任务转换为 DSL 交由任务服务执行。
func (s *Service) Start(ctx context.Context, cfg gpuburn.Config) (gpuburn.Response, error) {
	if len(cfg.Servers) == 0 {
		return gpuburn.Response{}, fmt.Errorf("服务器列表不能为空")
	}
	if cfg.Duration <= 0 {
		return gpuburn.Response{}, fmt.Errorf("测试持续时间必须大于 0")
	}

	targets, err := s.buildTargets(cfg.Servers)
	if err != nil {
		return gpuburn.Response{}, err
	}
	steps, err := s.buildSteps(cfg)
	if err != nil {
		return gpuburn.Response{}, err
	}

	taskReq := tasks.GenericTaskRequest{
		Name:    fmt.Sprintf("gpu_burn_%d", cfg.Duration),
		Type:    "gpu_burn",
		Targets: targets,
		Options: tasks.Options{Parallel: true, Wait: false},
		Steps:   steps,
	}
	tm, err := s.tasks.Start(ctx, "", taskReq)
	if err != nil {
		return gpuburn.Response{}, err
	}
	return gpuburn.Response{
		TestID:            tm.TaskID,
		Status:            tm.Status,
		Message:           "测试已启动",
		EstimatedDuration: cfg.Duration + 30,
	}, nil
}

func (s *Service) buildTargets(servers []string) ([]tasks.Target, error) {
	var out []tasks.Target
	for _, ip := range servers {
		cfg := s.cfg.Resolve(ip)
		if cfg.Username == "" {
			return nil, fmt.Errorf("未配置服务器 %s 的 SSH 用户名", ip)
		}
		out = append(out, tasks.Target{
			IP:       ip,
			Port:     cfg.EffectivePort(),
			Username: cfg.Username,
			Password: cfg.Password,
		})
	}
	return out, nil
}

func (s *Service) buildSteps(cfg gpuburn.Config) ([]tasks.Step, error) {
	dir := strings.TrimSpace(cfg.RemoteDir)
	if dir == "" {
		dir = "/tmp/aidoc/gpu_burn"
	}
	binaryPath := cfg.BinaryPath
	if strings.TrimSpace(binaryPath) == "" {
		binaryPath = filepath.Join(dir, "gpu_burn")
	}
	runDir := chooseRunDir(binaryPath, dir)
	logPath := filepath.ToSlash(filepath.Join(dir, "burn.log"))

	duration := cfg.Duration
	if duration <= 0 {
		duration = 60
	}

	steps := []tasks.Step{}
	if dir != "" {
		steps = append(steps, tasks.Step{Name: "prepare", Run: "mkdir -p " + filepath.ToSlash(dir), Sudo: false})
	}
	if !cfg.SkipUpload {
		bin, err := emb.Read("gpu_burn/gpu_burn")
		if err != nil {
			return nil, err
		}
		steps = append(steps,
			tasks.Step{Name: "upload", UploadPath: filepath.ToSlash(binaryPath) + ".b64", UploadData: base64.StdEncoding.EncodeToString(bin), Sudo: true},
			tasks.Step{Name: "decode", Run: fmt.Sprintf("cd %s && base64 -d %s > %s && chmod +x %s", filepath.ToSlash(runDir), filepath.Base(binaryPath)+".b64", filepath.Base(binaryPath), filepath.Base(binaryPath)), TimeoutSec: 120, Sudo: true},
		)
		// 远端生成 compare.ptx：下载 compare.cu 并编译
		steps = append(steps,
			tasks.Step{Name: "download-compare", Run: fmt.Sprintf("cd %s && bash -lc 'curl -fsSL https://raw.githubusercontent.com/wilicc/gpu-burn/master/compare.cu -o compare.cu'", filepath.ToSlash(runDir)), TimeoutSec: 120, Sudo: true},
			tasks.Step{Name: "compile-compare", Run: fmt.Sprintf("cd %s && bash -lc 'nvccbin=$(command -v nvcc || echo /usr/local/cuda/bin/nvcc); \"$nvccbin\" -ptx compare.cu -o compare.ptx'", filepath.ToSlash(runDir)), TimeoutSec: 300, Sudo: true},
		)
	}
	steps = append(steps,
		tasks.Step{Name: "run", Run: fmt.Sprintf("cd %s && bash -lc './%s -c compare.ptx %d > %s 2>&1'", filepath.ToSlash(runDir), filepath.Base(binaryPath), duration, filepath.ToSlash(logPath)), TimeoutSec: duration + 180, Sudo: true},
		tasks.Step{Name: "append-power", Run: fmt.Sprintf("bash -lc 'i=0; nvidia-smi --query-gpu=power.draw --format=csv,noheader,nounits | while read v; do echo Power[${i}] ${v} | tee -a %s; i=$((i+1)); done'", filepath.ToSlash(logPath)), TimeoutSec: 30, Sudo: true},
		tasks.Step{Name: "read-log", Run: fmt.Sprintf("bash -lc 'tail -n 200 %s'", filepath.ToSlash(logPath)), TimeoutSec: 30, Sudo: true},
	)
	return steps, nil
}

// Status 返回任务详情。
func (s *Service) Status(ctx context.Context, taskID string) (gpuburn.Test, bool) {
	test, err := s.fromTask(ctx, taskID)
	if err != nil {
		return gpuburn.Test{}, false
	}
	return test, true
}

// Results 返回任务结果。
func (s *Service) Results(ctx context.Context, taskID string) ([]gpuburn.Result, bool) {
	test, err := s.fromTask(ctx, taskID)
	if err != nil {
		return nil, false
	}
	return test.Results, true
}

// Cancel 取消任务。
func (s *Service) Cancel(ctx context.Context, taskID string) bool {
	return s.tasks.Cancel(ctx, taskID) == nil
}

// List 返回全部任务。
func (s *Service) List(ctx context.Context) []gpuburn.Test {
	list, _, err := s.tasks.ListWithFilters(ctx, tasksrepo.ListOptions{Type: "gpu_burn", Page: 1, Size: 1000})
	if err != nil {
		return nil
	}
	out := make([]gpuburn.Test, 0, len(list))
	for _, tm := range list {
		if t, err := s.fromTask(ctx, tm.TaskID); err == nil {
			out = append(out, t)
		}
	}
	return out
}

// ServersStatus 返回服务器状态（依赖 SSH 配置）。
func (s *Service) ServersStatus(servers []string) []gpuburn.ServerStatus {
	status := make([]gpuburn.ServerStatus, 0, len(servers))
	for _, ip := range servers {
		cfg := s.cfg.Resolve(ip)
		st := gpuburn.ServerStatus{IP: ip, Status: "online", GPUCount: 1, GPUInfo: []interface{}{}, Message: "连接信息可用"}
		if cfg.Username == "" {
			st.Status = "offline"
			st.Message = "缺少 SSH 用户"
		}
		status = append(status, st)
	}
	return status
}

// Cleanup 兼容接口（不删除任务，仅返回 0）。
func (s *Service) Cleanup(int) int { return 0 }

// Health 返回健康状况。
func (s *Service) Health(ctx context.Context) gpuburn.Health {
	list, _, err := s.tasks.ListWithFilters(ctx, tasksrepo.ListOptions{Type: "gpu_burn"})
	if err != nil {
		return gpuburn.Health{Status: "unhealthy", ActiveTests: 0}
	}
	active := 0
	for _, tm := range list {
		if tm.Status == "pending" || tm.Status == "running" {
			active++
		}
	}
	return gpuburn.Health{Status: "healthy", ActiveTests: active}
}

func (s *Service) fromTask(ctx context.Context, taskID string) (gpuburn.Test, error) {
	tm, tgts, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return gpuburn.Test{}, err
	}
	var cfg gpuburn.Config
	_ = json.Unmarshal([]byte(tm.Payload), &cfg)
	results := make([]gpuburn.Result, 0, len(tgts))
	succ := 0
	fail := 0
	for _, t := range tgts {
		var outBuf bytes.Buffer
		logs, _ := s.tasks.LogsByTaskAndIP(ctx, taskID, t.ServerIP)
		for _, l := range logs {
			if strings.TrimSpace(l.Stdout) != "" {
				outBuf.WriteString(l.Stdout)
				outBuf.WriteString("\n")
			}
			if strings.TrimSpace(l.Stderr) != "" {
				outBuf.WriteString(l.Stderr)
				outBuf.WriteString("\n")
			}
		}
		// 服务器层面计数
		if t.Status == "completed" && strings.TrimSpace(t.LastError) == "" {
			succ++
		} else if t.Status == "failed" || strings.TrimSpace(t.LastError) != "" {
			fail++
		}
		// 解析每 GPU 指标
		per := parsePerGpuMetrics(outBuf.String())
		if len(per) == 0 {
			g, temp, pwr := parseMetrics(outBuf.String())
			results = append(results, gpuburn.Result{
				ServerIP:    t.ServerIP,
				GPUID:       0,
				TestID:      taskID,
				Status:      t.Status,
				StartTime:   tm.StartedAt.Format(time.RFC3339),
				EndTime:     formatTimePtr(t.EndedAt),
				Duration:    t.Duration,
				GFLOPS:      g,
				Temperature: temp,
				PowerUsage:  pwr,
				Error:       t.LastError,
				RawOutput:   "",
			})
			continue
		}
		for _, pg := range per {
			results = append(results, gpuburn.Result{
				ServerIP:    t.ServerIP,
				GPUID:       pg.Index,
				TestID:      taskID,
				Status:      t.Status,
				StartTime:   tm.StartedAt.Format(time.RFC3339),
				EndTime:     formatTimePtr(t.EndedAt),
				Duration:    t.Duration,
				GFLOPS:      pg.GFLOPS,
				Temperature: pg.Temp,
				PowerUsage:  pg.Power,
				MemoryUsed:  pg.Mem,
				Error:       t.LastError,
				RawOutput:   "",
			})
		}
	}
	return gpuburn.Test{
		TestID:            tm.TaskID,
		Config:            gpuburn.Config{Duration: cfg.Duration, Servers: extractServers(tgts)},
		Status:            tm.Status,
		CreatedAt:         tm.CreatedAt.Format(time.RFC3339),
		StartedAt:         tm.StartedAt.Format(time.RFC3339),
		CompletedAt:       formatTimePtr(tm.CompletedAt),
		Results:           results,
		TotalServers:      len(tgts),
		SuccessfulServers: succ,
		FailedServers:     fail,
		Message:           tm.Payload,
	}, nil
}

func parseMetrics(s string) (float64, float64, float64) {
	var gflops float64
	var temp float64
	var power float64
	rg := regexp.MustCompile(`([0-9]+(?:\.[0-9]+)?)\s*(?:Gflop/s|GFLOPS)`)
	for _, m := range rg.FindAllStringSubmatch(s, -1) {
		if len(m) > 1 {
			if v, err := strconv.ParseFloat(m[1], 64); err == nil {
				if v > gflops {
					gflops = v
				}
			}
		}
	}
	rt := regexp.MustCompile(`temps:\s*([0-9]+)\s*C(?:\s*-\s*([0-9]+)\s*C)?`)
	if mm := rt.FindStringSubmatch(s); len(mm) >= 2 {
		if v, err := strconv.ParseFloat(mm[1], 64); err == nil {
			if v > temp {
				temp = v
			}
		}
		if len(mm) >= 3 {
			if v, err := strconv.ParseFloat(mm[2], 64); err == nil {
				if v > temp {
					temp = v
				}
			}
		}
	}
	rp := regexp.MustCompile(`Power\s*([0-9]+(?:\.[0-9]+)?)`)
	if pm := rp.FindStringSubmatch(s); len(pm) > 1 {
		if v, err := strconv.ParseFloat(pm[1], 64); err == nil {
			power = v
		}
	}
	return gflops, temp, power
}

// parsePerGpuMetrics 解析每个 GPU 的指标（GFLOPS、温度）。
// 依据 gpu-burn 的 "proc'd" 与 "temps" 行进行拆分；功耗字段按需扩展。
type perGpu struct {
	Index  int
	GFLOPS float64
	Temp   float64
	Power  float64
	Mem    float64
}

func parsePerGpuMetrics(s string) []perGpu {
	idxMap := map[int]struct{}{}
	rh := regexp.MustCompile(`(?m)^GPU\s+(\d+)\s*:`)
	for _, m := range rh.FindAllStringSubmatch(s, -1) {
		if len(m) > 1 {
			if v, err := strconv.Atoi(m[1]); err == nil {
				idxMap[v] = struct{}{}
			}
		}
	}
	lines := strings.Split(s, "\n")
	// 解析每卡内存使用（Initialized device X ... using N MB of it）
	memMap := map[int]float64{}
	rm := regexp.MustCompile(`Initialized\s+device\s+(\d+)\s+with\s+\d+\s+MB\s+of\s+memory\s*\(\s*\d+\s+MB\s+available,\s+using\s+(\d+)\s+MB\s+of\s+it\)`)
	for _, ln := range lines {
		if m := rm.FindStringSubmatch(ln); len(m) > 2 {
			if idx, err := strconv.Atoi(m[1]); err == nil {
				if mv, err2 := strconv.ParseFloat(m[2], 64); err2 == nil {
					memMap[idx] = mv
				}
			}
		}
	}
	var lastProc string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "proc'd:") {
			lastProc = lines[i]
			break
		}
	}
	var gflopsList []float64
	if lastProc != "" {
		rg := regexp.MustCompile(`\((\d+(?:\.\d+)?)\s*Gflop/s\)`)
		for _, m := range rg.FindAllStringSubmatch(lastProc, -1) {
			if len(m) > 1 {
				if v, err := strconv.ParseFloat(m[1], 64); err == nil {
					gflopsList = append(gflopsList, v)
				}
			}
		}
	}
	var lastTemps string
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.Contains(lines[i], "temps:") {
			lastTemps = lines[i]
			break
		}
	}
	var tempsList []float64
	if lastTemps != "" {
		seg := lastTemps[strings.Index(lastTemps, "temps:")+6:]
		parts := strings.Split(strings.TrimSpace(seg), "-")
		for _, p := range parts {
			rp := regexp.MustCompile(`(\d+)\s*C`)
			if m := rp.FindStringSubmatch(strings.TrimSpace(p)); len(m) > 1 {
				if v, err := strconv.ParseFloat(m[1], 64); err == nil {
					tempsList = append(tempsList, v)
				}
			}
		}
	}
	// 解析每卡功耗（Power[i] VALUE）
	powerMap := map[int]float64{}
	rp := regexp.MustCompile(`Power\[(\d+)\]\s+([0-9]+(?:\.[0-9]+)?)`)
	for _, ln := range lines {
		if m := rp.FindStringSubmatch(ln); len(m) > 2 {
			if idx, err := strconv.Atoi(m[1]); err == nil {
				if pv, err2 := strconv.ParseFloat(m[2], 64); err2 == nil {
					powerMap[idx] = pv
				}
			}
		}
	}

	n := len(gflopsList)
	if len(tempsList) > n {
		n = len(tempsList)
	}
	if n == 0 && len(idxMap) == 0 {
		return []perGpu{}
	}
	indices := make([]int, 0, len(idxMap))
	for k := range idxMap {
		indices = append(indices, k)
	}
	if len(indices) == 0 {
		for i := 0; i < n; i++ {
			indices = append(indices, i)
		}
	} else {
		sort.Ints(indices)
		if len(indices) > n {
			indices = indices[:n]
		}
	}
	out := make([]perGpu, 0, len(indices))
	for i := 0; i < len(indices); i++ {
		pg := perGpu{Index: indices[i]}
		if i < len(gflopsList) {
			pg.GFLOPS = gflopsList[i]
		}
		if i < len(tempsList) {
			pg.Temp = tempsList[i]
		}
		if mv, ok := memMap[pg.Index]; ok {
			pg.Mem = mv
		}
		if pv, ok := powerMap[pg.Index]; ok {
			pg.Power = pv
		}
		out = append(out, pg)
	}
	return out
}

func extractServers(tgts []tasksrepo.TaskTarget) []string {
	out := make([]string, 0, len(tgts))
	for _, t := range tgts {
		out = append(out, t.ServerIP)
	}
	return out
}

func formatTimePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func chooseRunDir(path, fallbackDir string) string {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return filepath.ToSlash(fallbackDir)
	}
	return filepath.ToSlash(dir)
}
