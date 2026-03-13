package dcgm

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/dcgm"
	"aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/config"
	tasksrepo "aidoc-backend/internal/repo/tasks"
	tasksvc "aidoc-backend/internal/service/tasks"
)

// Service 使用通用任务执行器调度 DCGM 脚本。
type Service struct {
	tasks *tasksvc.Service
	cfg   config.SSHConfig
}

// NewService 创建服务。
func NewService(tasksSvc *tasksvc.Service, cfg config.SSHConfig) *Service {
	return &Service{tasks: tasksSvc, cfg: cfg}
}

// Start 启动 DCGM 测试任务（异步执行，记录到 tasks 服务）。
func (s *Service) Start(ctx context.Context, req dcgm.TestRequest) (dcgm.TestResponse, error) {
	if s.tasks == nil {
		return dcgm.TestResponse{}, fmt.Errorf("任务服务未初始化")
	}
	if len(req.Servers) == 0 {
		return dcgm.TestResponse{}, fmt.Errorf("服务器列表不能为空")
	}
	if req.Duration < 60 || req.Duration > 3600 {
		return dcgm.TestResponse{}, fmt.Errorf("测试持续时间必须在 60-3600 秒之间")
	}

	targets, err := s.buildTargets(req.Servers)
	if err != nil {
		return dcgm.TestResponse{}, err
	}
	steps, logPath, err := s.buildSteps(req)
	if err != nil {
		return dcgm.TestResponse{}, err
	}

	taskReq := tasks.GenericTaskRequest{
		Name:    fmt.Sprintf("dcgm_%s", strings.TrimSpace(req.TestType)),
		Type:    "dcgm",
		Targets: targets,
		Options: tasks.Options{Parallel: req.ParallelTests, Wait: false, TimeoutSec: req.Duration + 120},
		Steps:   steps,
	}

	tm, err := s.tasks.Start(ctx, "", taskReq)
	if err != nil {
		return dcgm.TestResponse{}, err
	}
	test, _ := s.fromTask(ctx, &tm, nil, logPath)
	return dcgm.TestResponse{
		Success:           true,
		Message:           "测试已启动",
		TestID:            tm.TaskID,
		EstimatedDuration: req.Duration + 30,
		Test:              test,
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

func (s *Service) buildSteps(req dcgm.TestRequest) ([]tasks.Step, string, error) {
	dir := strings.TrimSpace(req.RemoteDir)
	if dir == "" {
		dir = "/tmp/aidoc/dcgm"
	}
	scriptPath := req.ScriptPath
	if strings.TrimSpace(scriptPath) == "" {
		scriptPath = filepath.Join(dir, "simple_dcgm_test.py")
	}
	runDir := chooseRunDir(scriptPath, dir)
	logPath := filepath.ToSlash(filepath.Join(runDir, "dcgm.log"))

	steps := []tasks.Step{}
	if dir != "" {
		steps = append(steps, tasks.Step{Name: "prepare", Run: "mkdir -p " + filepath.ToSlash(dir), Sudo: true})
	}
	if !req.SkipUpload {
		script, err := os.ReadFile(filepath.Join("resources", "remote-scripts", "dcgm", "simple_dcgm_test.py"))
		if err != nil {
			return nil, "", err
		}
		steps = append(steps, tasks.Step{Name: "upload-script", UploadPath: filepath.ToSlash(scriptPath), UploadData: string(script), Sudo: true})
	}
	testType := req.TestType
	if strings.TrimSpace(testType) == "" {
		testType = "NV_GPU_DCGM_R4_Stress"
	}
	testArg := strconv.Quote(testType)
	run := fmt.Sprintf("cd %s && ip=$(hostname -I | awk \"{print $1}\") && python3 %s %s %d ${ip} | tee %s", filepath.ToSlash(runDir), filepath.Base(scriptPath), testArg, req.Duration, filepath.ToSlash(logPath))
	steps = append(steps, tasks.Step{Name: "run", Run: run, TimeoutSec: req.Duration + 120, Sudo: true})
	return steps, logPath, nil
}

// Get 返回测试详情。
func (s *Service) Get(testID string) (dcgm.Test, bool) {
	if s.tasks == nil {
		return dcgm.Test{}, false
	}
	tm, tgts, err := s.tasks.Get(context.Background(), testID)
	if err != nil || tm == nil {
		return dcgm.Test{}, false
	}
	test, err := s.fromTask(context.Background(), tm, tgts, "")
	if err != nil {
		return dcgm.Test{}, false
	}
	return test, true
}

// List 返回历史列表。
func (s *Service) List(page, size int) ([]dcgm.Test, int) {
	if s.tasks == nil {
		return []dcgm.Test{}, 0
	}
	list, total, err := s.tasks.ListWithFilters(context.Background(), tasksrepo.ListOptions{Type: "dcgm", Page: page, Size: size})
	if err != nil {
		return []dcgm.Test{}, 0
	}
	out := make([]dcgm.Test, 0, len(list))
	for idx := range list {
		test, err := s.fromTask(context.Background(), &list[idx], nil, "")
		if err == nil {
			out = append(out, test)
		}
	}
	return out, int(total)
}

// Cancel 取消测试。
func (s *Service) Cancel(testID string) bool {
	if s.tasks == nil {
		return false
	}
	return s.tasks.Cancel(context.Background(), testID) == nil
}

// TestTypes 返回测试类型。
func (s *Service) TestTypes() []dcgm.TestType {
	return []dcgm.TestType{
		{Name: "NV_GPU_DCGM_R4_Stress", Description: "R4 Stress 测试"},
		{Name: "NV_GPU_DCGM_MEM_Stress", Description: "内存压力测试"},
		{Name: "custom", Description: "自定义测试"},
	}
}

// Status 返回服务状态。
func (s *Service) Status() map[string]any {
	if s.tasks == nil {
		return map[string]any{"active_tests": 0, "total_tests": 0}
	}
	list, _, err := s.tasks.ListWithFilters(context.Background(), tasksrepo.ListOptions{Type: "dcgm", Page: 1, Size: 1000})
	if err != nil {
		return map[string]any{"active_tests": 0, "total_tests": 0, "error": err.Error()}
	}
	active := 0
	for _, tm := range list {
		if tm.Status == "running" || tm.Status == "pending" {
			active++
		}
	}
	return map[string]any{
		"active_tests": active,
		"total_tests":  len(list),
	}
}

// Logs 返回测试日志。
func (s *Service) Logs(testID string) ([]dcgm.TestResult, bool) {
	test, ok := s.Get(testID)
	if !ok {
		return nil, false
	}
	return test.Results, true
}

func (s *Service) fromTask(ctx context.Context, tm *tasksrepo.TaskModel, tgts []tasksrepo.TaskTarget, logPath string) (dcgm.Test, error) {
	var req dcgm.TestRequest
	_ = json.Unmarshal([]byte(tm.Payload), &req)
	if tgts == nil {
		var err error
		tgts, err = s.tasks.Targets(ctx, tm.TaskID)
		if err != nil {
			tgts = []tasksrepo.TaskTarget{}
		}
	}
	if strings.TrimSpace(logPath) == "" {
		logPath = "/tmp/aidoc/dcgm/dcgm.log"
	}
	results := make([]dcgm.TestResult, 0, len(tgts))
	for _, t := range tgts {
		logs, _ := s.tasks.LogsByTaskAndIP(ctx, tm.TaskID, t.ServerIP)
		results = append(results, dcgm.TestResult{
			ServerIP: t.ServerIP,
			Status:   t.Status,
			Message:  t.Message,
			Start:    formatTimePtr(t.StartedAt),
			End:      formatTimePtr(t.EndedAt),
			Duration: t.Duration,
			LogPath:  logPath,
			Logs:     latestRunOutput(logs),
		})
	}
	test := dcgm.Test{
		TestID:      tm.TaskID,
		Request:     req,
		Status:      tm.Status,
		CreatedAt:   tm.CreatedAt.Format(time.RFC3339),
		StartedAt:   tm.StartedAt.Format(time.RFC3339),
		CompletedAt: formatTimePtr(tm.CompletedAt),
		Results:     results,
		Message:     tm.Result,
	}
	return test, nil
}

func formatTimePtr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func latestRunOutput(logs []tasksrepo.TaskExecLog) string {
	for i := len(logs) - 1; i >= 0; i-- {
		log := logs[i]
		if log.Phase != "run" {
			continue
		}
		if out := strings.TrimSpace(log.Stdout); out != "" {
			return out
		}
		if errOut := strings.TrimSpace(log.Stderr); errOut != "" {
			return errOut
		}
	}
	return ""
}

func chooseRunDir(path, fallbackDir string) string {
	dir := filepath.Dir(path)
	if dir == "" || dir == "." {
		return filepath.ToSlash(fallbackDir)
	}
	return filepath.ToSlash(dir)
}
