package p2pbandwidth

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	dom "aidoc-backend/internal/domain/gpu/p2pbandwidth"
	"aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/config"
	tasksrepo "aidoc-backend/internal/repo/tasks"
	tasksvc "aidoc-backend/internal/service/tasks"
)

// Service 通过通用任务执行器运行 P2P 带宽脚本。
type Service struct {
	tasks *tasksvc.Service
	cfg   config.SSHConfig
}

func NewService(tasksSvc *tasksvc.Service, cfg config.SSHConfig) *Service {
	return &Service{tasks: tasksSvc, cfg: cfg}
}

func (s *Service) Start(ctx context.Context, req dom.StartRequest) (*dom.Task, error) {
	if req.IP == "" {
		return nil, fmt.Errorf("ip 不能为空")
	}
	tgt, err := s.buildTarget(req.IP)
	if err != nil {
		return nil, err
	}
	steps, logPath, err := s.buildSteps(req)
	if err != nil {
		return nil, err
	}
	taskReq := tasks.GenericTaskRequest{
		Name:    "p2p_bandwidth",
		Type:    "gpu_p2p",
		Targets: []tasks.Target{tgt},
		Options: tasks.Options{Parallel: false, Wait: false},
		Steps:   steps,
	}
	tm, err := s.tasks.Start(ctx, "", taskReq)
	if err != nil {
		return nil, err
	}
	return s.fromTask(ctx, tm.TaskID, logPath)
}

func (s *Service) Get(ctx context.Context, id string) (*dom.Task, error) {
	return s.fromTask(ctx, id, "")
}

func (s *Service) List(ctx context.Context) []*dom.Task {
	list, _, err := s.tasks.ListWithFilters(ctx, tasksrepo.ListOptions{Type: "gpu_p2p", Page: 1, Size: 500})
	if err != nil {
		return nil
	}
	out := make([]*dom.Task, 0, len(list))
	for _, tm := range list {
		if t, err := s.fromTask(ctx, tm.TaskID, ""); err == nil {
			out = append(out, t)
		}
	}
	return out
}

func (s *Service) Cancel(ctx context.Context, id string) (*dom.Task, error) {
	if err := s.tasks.Cancel(ctx, id); err != nil {
		return nil, err
	}
	return s.fromTask(ctx, id, "")
}

func (s *Service) Status(ctx context.Context) dom.Stats {
	list, _, err := s.tasks.ListWithFilters(ctx, tasksrepo.ListOptions{Type: "gpu_p2p"})
	if err != nil {
		return dom.Stats{}
	}
	st := dom.Stats{}
	for _, tm := range list {
		st.Total++
		switch tm.Status {
		case "running":
			st.Running++
		case "completed":
			st.Completed++
		case "failed":
			st.Failed++
		case "cancelled":
			st.Cancelled++
		}
	}
	return st
}

func (s *Service) buildTarget(ip string) (tasks.Target, error) {
	cfg := s.cfg.Resolve(ip)
	if cfg.Username == "" {
		return tasks.Target{}, fmt.Errorf("未配置服务器 %s 的 SSH 用户名", ip)
	}
	return tasks.Target{IP: ip, Port: cfg.EffectivePort(), Username: cfg.Username, Password: cfg.Password}, nil
}

func (s *Service) buildSteps(req dom.StartRequest) ([]tasks.Step, string, error) {
	dir := strings.TrimSpace(req.RemoteDir)
	if dir == "" {
		dir = "/tmp/aidoc/p2p"
	}
	scriptPath := req.ScriptPath
	if strings.TrimSpace(scriptPath) == "" {
		scriptPath = filepath.Join(dir, "p2p_direct_test.py")
	}
	binPath := req.BinaryPath
	if strings.TrimSpace(binPath) == "" {
		binPath = filepath.Join(dir, "p2pBandwidthLatencyTest")
	}
	runDir := chooseRunDir(scriptPath, dir)
	logPath := filepath.ToSlash(filepath.Join(dir, "run.log"))

	steps := []tasks.Step{}
	if dir != "" {
		steps = append(steps, tasks.Step{Name: "prepare", Run: "mkdir -p " + filepath.ToSlash(dir), Sudo: true})
	}
	if !req.SkipUpload {
		script, err := os.ReadFile(filepath.Join("resources", "remote-scripts", "gpu_stress_tools", "P2P", "p2p_direct_test.py"))
		if err != nil {
			return nil, "", err
		}
		bin, err := os.ReadFile(filepath.Join("resources", "remote-scripts", "gpu_stress_tools", "P2P", "p2pBandwidthLatencyTest"))
		if err != nil {
			return nil, "", err
		}
		steps = append(steps,
			tasks.Step{Name: "upload-script", UploadPath: filepath.ToSlash(scriptPath), UploadData: string(script), Sudo: true},
			tasks.Step{Name: "upload-bin", UploadPath: filepath.ToSlash(binPath) + ".b64", UploadData: base64.StdEncoding.EncodeToString(bin), Sudo: true},
			tasks.Step{Name: "decode-bin", Run: fmt.Sprintf("cd %s && base64 -d %s > %s && chmod +x %s", filepath.ToSlash(runDir), filepath.Base(binPath)+".b64", filepath.Base(binPath), filepath.Base(binPath)), TimeoutSec: 120, Sudo: true},
		)
	}
	steps = append(steps,
		tasks.Step{Name: "run", Run: fmt.Sprintf("cd %s && python3 %s > %s 2>&1", filepath.ToSlash(runDir), filepath.Base(scriptPath), filepath.ToSlash(logPath)), TimeoutSec: 600, Sudo: true},
	)
	return steps, logPath, nil
}

func (s *Service) fromTask(ctx context.Context, taskID string, logPath string) (*dom.Task, error) {
	tm, tgts, err := s.tasks.Get(ctx, taskID)
	if err != nil {
		return nil, err
	}
	ip := ""
	if len(tgts) > 0 {
		ip = tgts[0].ServerIP
	}
	if strings.TrimSpace(logPath) == "" {
		logPath = "/tmp/aidoc/p2p/run.log"
	}
	return &dom.Task{
		ID:          tm.TaskID,
		IP:          ip,
		Status:      tm.Status,
		LogPath:     logPath,
		StartedAt:   tm.StartedAt.Format(time.RFC3339),
		CompletedAt: formatTimePtr(tm.CompletedAt),
		Error:       "", // last_error 可按需扩展
	}, nil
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
