package gpustress

import (
	"context"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"aidoc-backend/internal/domain/gpu/gpustress"
	"aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/config"
	cpuRepo "aidoc-backend/internal/repo/cpu"
	tasksrepo "aidoc-backend/internal/repo/tasks"
	tasksvc "aidoc-backend/internal/service/tasks"
	emb "aidoc-backend/resources/remote-scripts/gpu_stress_tools"
)

// Service 通过通用任务执行器调度 GPU 压测脚本。
type Service struct {
	tasksSvc *tasksvc.Service
	sshCfg   config.SSHConfig
	repo     *cpuRepo.Repository
}

// NewService 创建服务。
func NewService(tasksSvc *tasksvc.Service, sshCfg config.SSHConfig, repo *cpuRepo.Repository) *Service {
	return &Service{
		tasksSvc: tasksSvc,
		sshCfg:   sshCfg,
		repo:     repo,
	}
}

// Start 将压测转换为任务 DSL 交由任务服务执行。
func (s *Service) Start(ctx context.Context, req gpustress.Request) (gpustress.Response, error) {
	if len(req.Servers) == 0 {
		return gpustress.Response{}, fmt.Errorf("服务器列表不能为空")
	}
	if strings.TrimSpace(req.TestType) == "" {
		req.TestType = "gpu_burn"
	}

	targets, err := s.buildTargets(req.Servers)
	if err != nil {
		return gpustress.Response{}, err
	}
	steps, err := s.buildSteps(req)
	if err != nil {
		return gpustress.Response{}, err
	}

	taskReq := tasks.GenericTaskRequest{
		Name:    fmt.Sprintf("gpu_stress_%s", req.TestType),
		Type:    "gpu_stress",
		Targets: targets,
		Options: tasks.Options{
			Parallel: true,
			Wait:     false,
		},
		Steps: steps,
	}

	tm, err := s.tasksSvc.Start(ctx, "", taskReq)
	if err != nil {
		return gpustress.Response{}, err
	}
	test, _ := s.fromTask(ctx, tm.TaskID, req.TestType)
	return gpustress.Response{
		Success:           true,
		Message:           "GPU 压测任务已启动",
		TestID:            tm.TaskID,
		EstimatedDuration: estimatedDuration(req),
		Test:              test,
	}, nil
}

func (s *Service) buildTargets(servers []string) ([]tasks.Target, error) {
	var out []tasks.Target
	for _, ip := range servers {
		cfg := s.sshCfg.Resolve(ip)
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

func (s *Service) buildSteps(req gpustress.Request) ([]tasks.Step, error) {
	dir := strings.TrimSpace(req.RemoteDir)
	if dir == "" {
		dir = "/tmp/aidoc/gpu_stress"
	}
	logPath := filepath.ToSlash(filepath.Join(dir, "stress.log"))
	steps := []tasks.Step{}
	if dir != "" {
		steps = append(steps, tasks.Step{Name: "prepare", Run: "mkdir -p " + filepath.ToSlash(dir), Sudo: true})
	}
	skipUpload := req.SkipUpload
	switch req.TestType {
	case "p2p":
		scriptPath := fallbackPath(req.ScriptPath, filepath.Join(dir, "p2p_direct_test.py"))
		binPath := fallbackPath(req.BinaryPath, filepath.Join(dir, "p2pBandwidthLatencyTest"))
		runDir := chooseRunDir(scriptPath, dir)
		if !skipUpload {
			script, err := emb.Read("P2P/p2p_direct_test.py")
			if err != nil {
				return nil, err
			}
			bin, err := emb.Read("P2P/p2pBandwidthLatencyTest")
			if err != nil {
				return nil, err
			}
			steps = append(steps,
				tasks.Step{Name: "upload-script", UploadPath: filepath.ToSlash(scriptPath), UploadData: string(script), Sudo: true},
				tasks.Step{Name: "upload-tool", UploadPath: filepath.ToSlash(binPath) + ".b64", UploadData: base64.StdEncoding.EncodeToString(bin), Sudo: true},
				tasks.Step{Name: "decode-tool", Run: fmt.Sprintf("cd %s && base64 -d %s > %s && chmod +x %s", filepath.ToSlash(runDir), filepath.Base(binPath)+".b64", filepath.Base(binPath), filepath.Base(binPath)), TimeoutSec: 120, Sudo: true},
			)
		}
		steps = append(steps,
			tasks.Step{Name: "run", Run: fmt.Sprintf("cd %s && python3 %s > %s 2>&1", filepath.ToSlash(runDir), filepath.Base(scriptPath), filepath.ToSlash(logPath)), TimeoutSec: maxInt(req.P2PConfig, 600), Sudo: true},
		)
	case "fld":
		scriptPath := fallbackPath(req.ScriptPath, filepath.Join(dir, "fld_direct_test.py"))
		runDir := chooseRunDir(scriptPath, dir)
		if !skipUpload {
			script, err := emb.Read("FLD/fld_direct_test.py")
			if err != nil {
				return nil, err
			}
			steps = append(steps,
				tasks.Step{Name: "upload-script", UploadPath: filepath.ToSlash(scriptPath), UploadData: string(script), Sudo: true},
			)
		}
		steps = append(steps,
			tasks.Step{Name: "run", Run: fmt.Sprintf("cd %s && python3 %s > %s 2>&1", filepath.ToSlash(runDir), filepath.Base(scriptPath), filepath.ToSlash(logPath)), TimeoutSec: maxInt(req.FLDConfig, 900), Sudo: true},
		)
	default:
		duration := 60
		if req.GPUBurnConfig != nil && req.GPUBurnConfig.Duration > 0 {
			duration = req.GPUBurnConfig.Duration
		}
		binPath := fallbackPath(req.BinaryPath, filepath.Join(dir, "gpu_burn"))
		runDir := chooseRunDir(binPath, dir)
		if !skipUpload {
			bin, err := emb.Read("gpu_burn/gpu_burn")
			if err != nil {
				return nil, err
			}
			steps = append(steps,
				tasks.Step{Name: "upload-burn", UploadPath: filepath.ToSlash(binPath) + ".b64", UploadData: base64.StdEncoding.EncodeToString(bin), Sudo: true},
				tasks.Step{Name: "decode-burn", Run: fmt.Sprintf("cd %s && base64 -d %s > %s && chmod +x %s", filepath.ToSlash(runDir), filepath.Base(binPath)+".b64", filepath.Base(binPath), filepath.Base(binPath)), TimeoutSec: 120, Sudo: true},
			)
		}
		// 优先使用内置 compare.cu（embed），若不存在则下载，然后编译生成 compare.ptx
		cmp, _ := emb.Read("gpu_burn/compare.cu")
		if len(cmp) > 0 {
			steps = append(steps,
				tasks.Step{Name: "upload-compare-cu", UploadPath: filepath.ToSlash(filepath.Join(runDir, "compare.cu")), UploadData: string(cmp), Sudo: true},
			)
		} else {
			steps = append(steps,
				tasks.Step{Name: "download-compare", Run: fmt.Sprintf("cd %s && bash -lc 'if [ ! -f compare.cu ]; then if command -v curl >/dev/null 2>&1; then curl -fsSL https://raw.githubusercontent.com/wilicc/gpu-burn/master/compare.cu -o compare.cu; elif command -v wget >/dev/null 2>&1; then wget -qO compare.cu https://raw.githubusercontent.com/wilicc/gpu-burn/master/compare.cu; fi; fi'", filepath.ToSlash(runDir)), TimeoutSec: 120, Sudo: true},
			)
		}
		steps = append(steps,
			tasks.Step{Name: "compile-compare", Run: fmt.Sprintf("cd %s && bash -lc 'nvccbin=$(command -v nvcc || echo /usr/local/cuda/bin/nvcc); \"$nvccbin\" -ptx compare.cu -o compare.ptx'", filepath.ToSlash(runDir)), TimeoutSec: 300, Sudo: true},
			tasks.Step{Name: "verify-compare", Run: fmt.Sprintf("cd %s && bash -lc 'test -f compare.ptx && echo \"compare.ptx ready\" || echo \"compare.ptx missing: please install CUDA toolkit (nvcc) or pre-provide compare.ptx\"'", filepath.ToSlash(runDir)), TimeoutSec: 30, Sudo: true},
		)
		steps = append(steps,
			tasks.Step{Name: "run", Run: fmt.Sprintf("cd %s && bash -lc './%s -c compare.ptx %d > %s 2>&1'", filepath.ToSlash(runDir), filepath.Base(binPath), duration, filepath.ToSlash(logPath)), TimeoutSec: duration + 180, Sudo: true, OnError: "continue"},
			tasks.Step{Name: "append-power", Run: fmt.Sprintf("bash -lc 'i=0; nvidia-smi --query-gpu=power.draw --format=csv,noheader,nounits | while read v; do echo Power[${i}] ${v} | tee -a %s; i=$((i+1)); done'", filepath.ToSlash(logPath)), TimeoutSec: 30, Sudo: true, OnError: "continue"},
			tasks.Step{Name: "read-log", Run: fmt.Sprintf("bash -lc 'tail -n 200 %s'", filepath.ToSlash(logPath)), TimeoutSec: 30, Sudo: true},
		)
	}
	return steps, nil
}

// Get 返回任务详情。
func (s *Service) Get(ctx context.Context, taskID string) (gpustress.Test, bool) {
	test, err := s.fromTask(ctx, taskID, "")
	if err != nil {
		return gpustress.Test{}, false
	}
	return test, true
}

// History 返回任务历史。
func (s *Service) History(ctx context.Context, page, size int) ([]gpustress.Test, int) {
	list, total, err := s.tasksSvc.ListWithFilters(ctx, tasksrepo.ListOptions{Type: "gpu_stress", Page: page, Size: size})
	if err != nil {
		return nil, 0
	}
	out := make([]gpustress.Test, 0, len(list))
	for _, tm := range list {
		t, err := s.fromTask(ctx, tm.TaskID, "")
		if err == nil {
			out = append(out, t)
		}
	}
	return out, int(total)
}

// Cancel 取消任务。
func (s *Service) Cancel(ctx context.Context, taskID string) bool {
	return s.tasksSvc.Cancel(ctx, taskID) == nil
}

// TestTypes 返回可用测试类型。
func (s *Service) TestTypes() []gpustress.TestTypeInfo {
	return []gpustress.TestTypeInfo{
		{Name: "gpu_burn", Description: "GPU Burn 压测"},
		{Name: "fld", Description: "FLD 诊断"},
		{Name: "p2p", Description: "P2P 带宽测试"},
	}
}

// ServiceStatus 返回任务运行状态。
func (s *Service) ServiceStatus(ctx context.Context) map[string]any {
	list, _, err := s.tasksSvc.ListWithFilters(ctx, tasksrepo.ListOptions{Type: "gpu_stress"})
	if err != nil {
		return map[string]any{"active_tests": 0, "total_tests": 0}
	}
	active := 0
	for _, tm := range list {
		if tm.Status == "running" {
			active++
		}
	}
	return map[string]any{"active_tests": active, "total_tests": len(list)}
}

// Logs 返回任务的目标结果。
func (s *Service) Logs(ctx context.Context, taskID string) ([]gpustress.Result, bool) {
	test, err := s.fromTask(ctx, taskID, "")
	if err != nil {
		return nil, false
	}
	out := make([]gpustress.Result, 0, len(test.Results))
	for _, r := range test.Results {
		logs, _ := s.tasksSvc.LogsByTaskAndIP(ctx, taskID, r.ServerIP)
		var b strings.Builder
		for _, l := range logs {
			if strings.TrimSpace(l.Stdout) != "" {
				b.WriteString(l.Stdout)
				b.WriteString("\n")
			}
			if strings.TrimSpace(l.Stderr) != "" {
				b.WriteString(l.Stderr)
				b.WriteString("\n")
			}
		}
		r.Logs = b.String()
		out = append(out, r)
	}
	return out, true
}

// Servers 返回可用服务器列表（兼容旧接口）。
func (s *Service) Servers(ctx context.Context) ([]gpustress.ServerItem, error) {
	if s.repo == nil {
		return []gpustress.ServerItem{}, nil
	}
	rows, err := s.repo.ListGPU(ctx)
	if err != nil {
		return nil, err
	}
	servers := make([]gpustress.ServerItem, 0, len(rows))
	for _, row := range rows {
		server := gpustress.ServerItem{
			IP:         row.IPAddress,
			Hostname:   row.Name,
			Status:     row.Status,
			GPUCount:   row.GPUCount,
			GPUInfo:    []interface{}{},
			Location:   row.Location,
			LastUpdate: formatTime(row.LastUpdate),
		}
		for i := 0; i < row.GPUCount; i++ {
			server.GPUInfo = append(server.GPUInfo, map[string]any{
				"index":  i,
				"name":   row.GPUModel,
				"memory": row.Memory,
			})
		}
		servers = append(servers, server)
	}
	return servers, nil
}

func (s *Service) fromTask(ctx context.Context, taskID, fallbackType string) (gpustress.Test, error) {
	tm, tgts, err := s.tasksSvc.Get(ctx, taskID)
	if err != nil {
		return gpustress.Test{}, err
	}
	testType := fallbackType
	if testType == "" {
		testType = tm.Name
		if strings.HasPrefix(testType, "gpu_stress_") {
			testType = strings.TrimPrefix(testType, "gpu_stress_")
		}
	}
	results := make([]gpustress.Result, 0, len(tgts))
	succ := 0
	fail := 0
	for _, t := range tgts {
		status := t.Status
		msg := t.Message
		if status == "" {
			status = tm.Status
		}
		if status == "completed" && strings.TrimSpace(msg) == "" {
			succ++
		} else if status == "failed" || strings.TrimSpace(msg) != "" {
			fail++
		}
		results = append(results, gpustress.Result{
			ServerIP: t.ServerIP,
			Status:   status,
			Message:  msg,
			LogPath:  "/tmp/aidoc/gpu_stress/stress.log",
		})
	}
	return gpustress.Test{
		TestID:       tm.TaskID,
		TestType:     testType,
		Servers:      extractServers(tgts),
		Status:       tm.Status,
		CreatedAt:    tm.CreatedAt.Format(time.RFC3339),
		StartedAt:    tm.StartedAt.Format(time.RFC3339),
		CompletedAt:  formatTimePtr(tm.CompletedAt),
		Results:      results,
		Message:      tm.Payload,
		DurationSecs: 0,
	}, nil
}

func extractServers(tgts []tasksrepo.TaskTarget) []string {
	out := make([]string, 0, len(tgts))
	for _, t := range tgts {
		out = append(out, t.ServerIP)
	}
	return out
}

func estimatedDuration(req gpustress.Request) int {
	switch {
	case req.GPUBurnConfig != nil && req.GPUBurnConfig.Duration > 0:
		return req.GPUBurnConfig.Duration
	case req.FLDConfig != nil && req.FLDConfig.Duration > 0:
		return req.FLDConfig.Duration
	case req.P2PConfig != nil && req.P2PConfig.Duration > 0:
		return req.P2PConfig.Duration
	default:
		return 60
	}
}

func maxInt(cfg interface{}, def int) int {
	switch c := cfg.(type) {
	case *gpustress.FLDConfig:
		if c != nil && c.Duration > 0 {
			return c.Duration
		}
	case *gpustress.P2PConfig:
		if c != nil && c.Duration > 0 {
			return c.Duration
		}
	}
	return def
}

func formatTimePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func fallbackPath(custom, def string) string {
	if strings.TrimSpace(custom) != "" {
		return custom
	}
	return def
}

func chooseRunDir(path, fallbackDir string) string {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return filepath.ToSlash(fallbackDir)
	}
	return filepath.ToSlash(dir)
}
