package tasks

import (
    "context"
    "encoding/json"
    "encoding/hex"
    "errors"
    "crypto/rand"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "time"

	dsl "aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/aggregate"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	appLogger "aidoc-backend/internal/pkg/logger"
	ssh "aidoc-backend/internal/pkg/ssh"
	repo "aidoc-backend/internal/repo/tasks"

	"go.uber.org/zap"
	"gorm.io/datatypes"
)

type Service struct {
	repo *repo.Repository
	cfg  config.SSHConfig
}
type execCollector struct {
	items []repo.TaskExecLog
	seen  map[string]struct{}
}

func newExecCollector() *execCollector {
	return &execCollector{items: []repo.TaskExecLog{}, seen: make(map[string]struct{})}
}
func (c *execCollector) add(taskID, ip, phase, cmd, stdout, stderr string, ok bool) {
	key := phase + "|" + cmd + "|" + stdout + "|" + stderr + "|" + strconv.FormatBool(ok)
	if _, exists := c.seen[key]; exists {
		return
	}
	c.seen[key] = struct{}{}
	c.items = append(c.items, repo.TaskExecLog{TaskID: taskID, ServerIP: ip, Phase: phase, Command: cmd, Stdout: stdout, Stderr: stderr, Ok: ok, CreatedAt: time.Now()})
}
func (s *Service) flushCollector(ctx context.Context, c *execCollector) {
	if c == nil || len(c.items) == 0 {
		return
	}
	_ = s.repo.CreateLogsBulk(ctx, c.items)
}

func NewService(db *database.Client, cfg config.SSHConfig) *Service {
    return &Service{repo: repo.NewRepository(db.DB()), cfg: cfg}
}

func (s *Service) ListLastWeek(ctx context.Context) ([]repo.TaskModel, error) {
	since := time.Now().Add(-7 * 24 * time.Hour)
	return s.repo.ListSince(ctx, since)
}

func (s *Service) ListUpdatedSince(ctx context.Context, since time.Time) ([]repo.TaskModel, error) {
	return s.repo.ListUpdatedSince(ctx, since)
}

func (s *Service) ListCompletedSince(ctx context.Context, since time.Time) ([]repo.TaskModel, error) {
	return s.repo.ListCompletedSince(ctx, since)
}

func (s *Service) ListWithFilters(ctx context.Context, opt repo.ListOptions) ([]repo.TaskModel, int64, error) {
	return s.repo.ListWithFilters(ctx, opt)
}

func (s *Service) HardDelete(ctx context.Context, taskID string) error {
	if err := s.repo.DeleteTargetsByTaskID(ctx, taskID); err != nil {
		return err
	}
	if err := s.repo.DeleteByTaskID(ctx, taskID); err != nil {
		return err
	}
	return nil
}

func (s *Service) Targets(ctx context.Context, taskID string) ([]repo.TaskTarget, error) {
	return s.repo.ListTargets(ctx, taskID)
}

func (s *Service) TargetDelete(ctx context.Context, taskID, ip string) error {
	return s.repo.DeleteTarget(ctx, taskID, ip)
}

func (s *Service) TargetGet(ctx context.Context, taskID, ip string) (*repo.TaskTarget, error) {
	return s.repo.FindTarget(ctx, taskID, ip)
}

func (s *Service) LogsByTask(ctx context.Context, taskID string) ([]repo.TaskExecLog, error) {
	list, err := s.repo.ListLogsByTask(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if len(list) > 0 {
		return list, nil
	}
	tgts, err := s.repo.ListTargets(ctx, taskID)
	if err != nil {
		return []repo.TaskExecLog{}, nil
	}
	tm, _ := s.repo.FindByTaskID(ctx, taskID)
	var req dsl.GenericTaskRequest
	if tm != nil {
		_ = json.Unmarshal([]byte(tm.Payload), &req)
	}
	baseEnv := req.Options.Env
	var out []repo.TaskExecLog
	for _, t := range tgts {
		if len(t.Logs) == 0 {
			continue
		}
		var arr []map[string]any
		_ = json.Unmarshal(t.Logs, &arr)
		// 逐步匹配 DSL 步骤，给回退日志补充 command 字段
		runIdx := 0
		cdIdx := 0
		upIdx := 0
		for _, e := range arr {
			var created time.Time
			if v, ok := e["time"].(string); ok {
				if tm, er := time.Parse(time.RFC3339, v); er == nil {
					created = tm
				} else {
					created = time.Now()
				}
			} else {
				created = time.Now()
			}
			phase := ""
			if v, ok := e["phase"].(string); ok {
				phase = v
			}
			okb := false
			if v, ok := e["ok"].(bool); ok {
				okb = v
			}
			cmdStr := ""
			detail := ""
			if v, ok := e["detail"].(string); ok {
				detail = v
			}
			if phase == "run" {
				for i := runIdx; i < len(req.Steps); i++ {
					st := req.Steps[i]
					if strings.TrimSpace(st.Run) == "" {
						continue
					}
					envs := make([]string, 0)
					for k, v := range baseEnv {
						envs = append(envs, k+"="+v)
					}
					for k, v := range st.Env {
						envs = append(envs, k+"="+v)
					}
					prefix := ""
					if len(envs) > 0 {
						prefix = strings.Join(envs, " ") + " "
					}
					c := st.Run
					if st.Sudo {
						c = "sudo " + c
					}
					if st.TimeoutSec > 0 {
						c = "timeout " + strconv.Itoa(st.TimeoutSec) + " bash -lc '" + c + "'"
					} else {
						c = "bash -lc '" + c + "'"
					}
					cmdStr = prefix + c
					runIdx = i + 1
					break
				}
			} else if phase == "cd" {
				for i := cdIdx; i < len(req.Steps); i++ {
					st := req.Steps[i]
					if strings.TrimSpace(st.CD) == "" {
						continue
					}
					cmdStr = "bash -lc 'mkdir -p " + filepath.ToSlash(st.CD) + " && cd " + filepath.ToSlash(st.CD) + "'"
					cdIdx = i + 1
					break
				}
			} else if phase == "upload" {
				for i := upIdx; i < len(req.Steps); i++ {
					st := req.Steps[i]
					if strings.TrimSpace(st.UploadPath) == "" || strings.TrimSpace(st.UploadData) == "" {
						continue
					}
					p := filepath.ToSlash(st.UploadPath)
					eof := "AIDOC_EOF"
					cmdStr = "bash -lc 'cat > " + p + " <<'" + eof + "'\\n...\\n" + eof + "'"
					upIdx = i + 1
					break
				}
			}
			stdout := detail
			stderr := ""
			if !okb && detail != "" {
				stderr = detail
			}
			out = append(out, repo.TaskExecLog{TaskID: taskID, ServerIP: t.ServerIP, Phase: phase, Command: cmdStr, Stdout: stdout, Stderr: stderr, Ok: okb, CreatedAt: created})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Service) LogsByTaskAndIP(ctx context.Context, taskID, ip string) ([]repo.TaskExecLog, error) {
	list, err := s.repo.ListLogsByTaskAndIP(ctx, taskID, ip)
	if err != nil {
		return nil, err
	}
	if len(list) > 0 {
		return list, nil
	}
	t, er := s.repo.FindTarget(ctx, taskID, ip)
	if er != nil {
		return []repo.TaskExecLog{}, nil
	}
	tm, _ := s.repo.FindByTaskID(ctx, taskID)
	var req dsl.GenericTaskRequest
	if tm != nil {
		_ = json.Unmarshal([]byte(tm.Payload), &req)
	}
	baseEnv := req.Options.Env
	var out []repo.TaskExecLog
	if len(t.Logs) > 0 {
		var arr []map[string]any
		_ = json.Unmarshal(t.Logs, &arr)
		runIdx := 0
		cdIdx := 0
		upIdx := 0
		for _, e := range arr {
			var created time.Time
			if v, ok := e["time"].(string); ok {
				if tm, er := time.Parse(time.RFC3339, v); er == nil {
					created = tm
				} else {
					created = time.Now()
				}
			} else {
				created = time.Now()
			}
			phase := ""
			if v, ok := e["phase"].(string); ok {
				phase = v
			}
			okb := false
			if v, ok := e["ok"].(bool); ok {
				okb = v
			}
			cmdStr := ""
			detail := ""
			if v, ok := e["detail"].(string); ok {
				detail = v
			}
			if phase == "run" {
				for i := runIdx; i < len(req.Steps); i++ {
					st := req.Steps[i]
					if strings.TrimSpace(st.Run) == "" {
						continue
					}
					envs := make([]string, 0)
					for k, v := range baseEnv {
						envs = append(envs, k+"="+v)
					}
					for k, v := range st.Env {
						envs = append(envs, k+"="+v)
					}
					prefix := ""
					if len(envs) > 0 {
						prefix = strings.Join(envs, " ") + " "
					}
					c := st.Run
					if st.Sudo {
						c = "sudo " + c
					}
					if st.TimeoutSec > 0 {
						c = "timeout " + strconv.Itoa(st.TimeoutSec) + " bash -lc '" + c + "'"
					} else {
						c = "bash -lc '" + c + "'"
					}
					cmdStr = prefix + c
					runIdx = i + 1
					break
				}
			} else if phase == "cd" {
				for i := cdIdx; i < len(req.Steps); i++ {
					st := req.Steps[i]
					if strings.TrimSpace(st.CD) == "" {
						continue
					}
					cmdStr = "bash -lc 'mkdir -p " + filepath.ToSlash(st.CD) + " && cd " + filepath.ToSlash(st.CD) + "'"
					cdIdx = i + 1
					break
				}
			} else if phase == "upload" {
				for i := upIdx; i < len(req.Steps); i++ {
					st := req.Steps[i]
					if strings.TrimSpace(st.UploadPath) == "" || strings.TrimSpace(st.UploadData) == "" {
						continue
					}
					p := filepath.ToSlash(st.UploadPath)
					eof := "AIDOC_EOF"
					cmdStr = "bash -lc 'cat > " + p + " <<'" + eof + "'\\n...\\n" + eof + "'"
					upIdx = i + 1
					break
				}
			}
			stdout := detail
			stderr := ""
			if !okb && detail != "" {
				stderr = detail
			}
			out = append(out, repo.TaskExecLog{TaskID: taskID, ServerIP: ip, Phase: phase, Command: cmdStr, Stdout: stdout, Stderr: stderr, Ok: okb, CreatedAt: created})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (s *Service) Start(ctx context.Context, startedBy string, req dsl.GenericTaskRequest) (repo.TaskModel, error) {
	if startedBy != "" {
		req.StartedBy = startedBy
	}
	if !req.Valid() {
		return repo.TaskModel{}, errors.New("无效任务")
	}
	b, _ := json.Marshal(req)
    now := time.Now()
    tm := repo.TaskModel{TaskID: genTaskID(), Type: req.Type, Name: req.Name, StartedBy: req.StartedBy, Status: "running", Payload: string(b), LogsPath: "", CreatedAt: now, StartedAt: now, UpdatedAt: now}
	if err := s.repo.Create(ctx, &tm); err != nil {
		return repo.TaskModel{}, err
	}
	ips := make([]string, 0, len(req.Targets))
	for _, t := range req.Targets {
		ips = append(ips, t.IP)
	}
	if err := s.repo.CreateTargets(ctx, tm.TaskID, ips); err != nil {
		return repo.TaskModel{}, err
	}
	for _, t := range req.Targets {
		tt := time.Now()
		_ = s.repo.UpdateTarget(ctx, tm.TaskID, t.IP, map[string]any{"status": "installing", "message": "排队执行", "started_at": &tt, "updated_at": time.Now()})
		s.appendTargetLog(ctx, tm.TaskID, t.IP, "queued", true, "任务入队")
		s.appendExecLog(ctx, tm.TaskID, t.IP, "queued", "", "", "", true)
	}
	if req.Options.Wait {
		// 阻塞执行模式
		// 直接在当前请求上下文内完成所有步骤
		// 返回时已包含最终状态与聚合结果
		s.execute(ctx, tm.TaskID, req)
		m, err := s.repo.FindByTaskID(ctx, tm.TaskID)
		if err != nil {
			return tm, nil
		}
		return *m, nil
	}
	// 异步执行模式
	// 使用新的后台上下文
	// 避免请求结束导致上下文取消
	// 保证日志与数据库写入不受请求生命周期影响
	go s.execute(context.Background(), tm.TaskID, req)
	return tm, nil
}

func (s *Service) Get(ctx context.Context, taskID string) (*repo.TaskModel, []repo.TaskTarget, error) {
	m, err := s.repo.FindByTaskID(ctx, taskID)
	if err != nil {
		return nil, nil, err
	}
	tgts, err := s.repo.ListTargets(ctx, taskID)
	if err != nil {
		return nil, nil, err
	}
	return m, tgts, nil
}

func (s *Service) Cancel(ctx context.Context, taskID string) error {
	return s.repo.UpdateFields(ctx, taskID, map[string]any{"status": "cancelled", "completed_at": time.Now(), "updated_at": time.Now()})
}

func (s *Service) Retry(ctx context.Context, taskID string, targets []string) error {
	m, err := s.repo.FindByTaskID(ctx, taskID)
	if err != nil {
		return err
	}
	var req dsl.GenericTaskRequest
	_ = json.Unmarshal([]byte(m.Payload), &req)
	var retryTargets []dsl.Target
	if len(targets) == 0 {
		retryTargets = req.Targets
	} else {
		for _, t := range req.Targets {
			for _, ip := range targets {
				if strings.TrimSpace(ip) == t.IP {
					retryTargets = append(retryTargets, t)
					break
				}
			}
		}
	}
	if err := s.repo.UpdateFields(ctx, taskID, map[string]any{"status": "running", "completed_at": nil, "updated_at": time.Now()}); err != nil {
		return err
	}
	go func() {
		// 重试执行在后台上下文中运行
		// 后台上下文独立于请求
		// 保证目标执行与聚合写入完整可靠
		bctx := context.Background()
		s.executeTargets(bctx, taskID, req, retryTargets)
		tgts, _ := s.repo.ListTargets(bctx, taskID)
		agg := aggregate.AggregateGeneric(taskID, tgts)
		if err := aggregate.WriteResult(bctx, s.repo, taskID, "completed", time.Now(), agg); err != nil {
			if appLogger.L() != nil {
				appLogger.L().Error("write result failed", zap.String("task_id", taskID), zap.Error(err))
			}
			t := time.Now()
			_ = s.repo.UpdateFields(bctx, taskID, map[string]any{"status": "completed", "completed_at": &t, "updated_at": time.Now()})
		}
	}()
	return nil
}

func (s *Service) execute(ctx context.Context, taskID string, req dsl.GenericTaskRequest) {
	defer func() {
		if r := recover(); r != nil {
			_ = s.repo.UpdateFields(ctx, taskID, map[string]any{"status": "failed", "updated_at": time.Now()})
			if appLogger.L() != nil {
				appLogger.L().Error("task execute panic", zap.String("task_id", taskID), zap.Any("err", r))
			}
		}
	}()
	taskCol := newExecCollector()
	taskCol.add(taskID, "", "task.start", "", "", "", true)
	s.executeTargets(ctx, taskID, req, req.Targets)
	tgts, _ := s.repo.ListTargets(ctx, taskID)
	agg := aggregate.AggregateGeneric(taskID, tgts)
	_ = aggregate.WriteResult(ctx, s.repo, taskID, "completed", time.Now(), agg)
	taskCol.add(taskID, "", "task.completed", "", "", "", true)
	s.flushCollector(ctx, taskCol)
}

func (s *Service) executeTargets(ctx context.Context, taskID string, req dsl.GenericTaskRequest, targets []dsl.Target) {
	defer func() {
		if r := recover(); r != nil {
			if appLogger.L() != nil {
				appLogger.L().Error("execute targets panic", zap.String("task_id", taskID), zap.Any("err", r))
			}
		}
	}()
	parallel := req.Options.Parallel
	if parallel {
		done := make(chan struct{}, len(targets))
		for _, t := range targets {
			go func(target dsl.Target) {
				s.appendExecLog(ctx, taskID, target.IP, "target.start", "", "", "", true)
				s.executeOnTarget(ctx, taskID, target, req)
				s.appendExecLog(ctx, taskID, target.IP, "target.done", "", "", "", true)
				done <- struct{}{}
			}(t)
		}
		for range targets {
			<-done
		}
	} else {
		for _, t := range targets {
			s.appendExecLog(ctx, taskID, t.IP, "target.start", "", "", "", true)
			s.executeOnTarget(ctx, taskID, t, req)
			s.appendExecLog(ctx, taskID, t.IP, "target.done", "", "", "", true)
		}
	}
}

func (s *Service) executeOnTarget(ctx context.Context, taskID string, t dsl.Target, req dsl.GenericTaskRequest) {
	start := time.Now()
	_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "installing", "message": "开始执行", "started_at": &start, "updated_at": time.Now()})
	s.appendTargetLog(ctx, taskID, t.IP, "start", true, "初始化")
	col := newExecCollector()
	port := t.Port
	if port <= 0 {
		port = 22
	}
	info := &ssh.Info{Host: t.IP, Port: strconv.Itoa(port), User: t.Username, Pwd: t.Password, KeyPath: s.cfg.PrivateKey, KeyPass: s.cfg.Passphrase}
	if req.Proxy != nil {
		pport := req.Proxy.Port
		if pport <= 0 {
			pport = 22
		}
		info.ProxyHost = req.Proxy.IP
		info.ProxyPort = strconv.Itoa(pport)
		info.ProxyUser = req.Proxy.Username
		info.ProxyPwd = req.Proxy.Password
	}
	helper := ssh.NewHelperWithPwd(info, ssh.NewCommonServerCmdFinishAdapter(), ssh.NewCommonServerPwdEnterAdapter(t.Password))
	defer helper.Close()
	if err := helper.Connect(); err != nil {
		tnow := time.Now()
		_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "failed", "message": err.Error(), "ended_at": &tnow, "updated_at": time.Now()})
		s.appendTargetLog(ctx, taskID, t.IP, "connect", false, err.Error())
		col.add(taskID, t.IP, "connect", "", "", err.Error(), false)
		s.flushCollector(ctx, col)
		return
	}
	s.appendTargetLog(ctx, taskID, t.IP, "connect", true, "连接成功")
	col.add(taskID, t.IP, "connect", "", "", "", true)
	baseEnv := req.Options.Env
	named := make(map[string]dsl.Step)
	order := make([]dsl.Step, 0, len(req.Steps))
	for i, st := range req.Steps {
		if strings.TrimSpace(st.Name) == "" {
			st.Name = "step-" + strconv.Itoa(i+1)
		}
		named[st.Name] = st
		order = append(order, st)
	}
	completed := map[string]bool{}
	for _, st := range order {
		depsOK := true
		for _, d := range st.DependsOn {
			if !completed[d] {
				depsOK = false
				break
			}
		}
		if !depsOK {
			_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"message": "依赖未满足: " + strings.Join(st.DependsOn, ","), "updated_at": time.Now()})
			s.appendTargetLog(ctx, taskID, t.IP, "depends_on", false, strings.Join(st.DependsOn, ","))
			if strings.ToLower(strings.TrimSpace(st.OnError)) != "continue" {
				tt := time.Now()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "failed", "ended_at": &tt, "updated_at": time.Now()})
				s.flushCollector(ctx, col)
				end := time.Now()
				dur := end.Sub(start).Seconds()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"duration": dur})
				return
			} else {
				continue
			}
		}
		if st.CD != "" {
			cmdStr := "bash -lc 'mkdir -p " + filepath.ToSlash(st.CD) + " && cd " + filepath.ToSlash(st.CD) + "'"
			col.add(taskID, t.IP, "dsl", cmdStr, "", "", true)
			out, cdErr := helper.RunCommand(cmdStr)
			s.appendTargetLog(ctx, taskID, t.IP, "cd", cdErr == nil, filepath.ToSlash(st.CD))
			col.add(taskID, t.IP, "cd", cmdStr, out, errString(cdErr), cdErr == nil)
			if cdErr != nil && strings.ToLower(strings.TrimSpace(st.OnError)) != "continue" {
				tt := time.Now()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "failed", "ended_at": &tt, "updated_at": time.Now(), "last_error": cdErr.Error()})
				s.flushCollector(ctx, col)
				end := time.Now()
				dur := end.Sub(start).Seconds()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"duration": dur})
				return
			}
		}
		if st.UploadPath != "" && st.UploadData != "" {
			p := filepath.ToSlash(st.UploadPath)
			dir := filepath.ToSlash(filepath.Dir(p))
			mkCmd := "bash -lc 'mkdir -p " + dir + "'"
			col.add(taskID, t.IP, "dsl", mkCmd, "", "", true)
			outMk, mkErr := helper.RunCommand(mkCmd)
			col.add(taskID, t.IP, "upload", mkCmd, outMk, errString(mkErr), mkErr == nil)
			if mkErr != nil && strings.ToLower(strings.TrimSpace(st.OnError)) != "continue" {
				tt := time.Now()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "failed", "ended_at": &tt, "updated_at": time.Now(), "last_error": mkErr.Error()})
				s.flushCollector(ctx, col)
				end := time.Now()
				dur := end.Sub(start).Seconds()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"duration": dur})
				return
			}

			outUp := ""
			upErr := helper.Upload([]byte(st.UploadData), p)
			s.appendTargetLog(ctx, taskID, t.IP, "upload", upErr == nil, p)
			col.add(taskID, t.IP, "upload", "sftp.upload "+p, outUp, errString(upErr), upErr == nil)
			if upErr != nil && strings.ToLower(strings.TrimSpace(st.OnError)) != "continue" {
				tt := time.Now()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "failed", "ended_at": &tt, "updated_at": time.Now(), "last_error": upErr.Error()})
				s.flushCollector(ctx, col)
				end := time.Now()
				dur := end.Sub(start).Seconds()
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"duration": dur})
				return
			}
		}
		if st.Run != "" {
			envs := make([]string, 0)
			for k, v := range baseEnv {
				envs = append(envs, k+"="+v)
			}
			for k, v := range st.Env {
				envs = append(envs, k+"="+v)
			}
			prefix := ""
			if len(envs) > 0 {
				prefix = strings.Join(envs, " ") + " "
			}
			inner := st.Run
			quotedInner := shellQuoteSingle(inner)
			cmd := "bash -lc '" + quotedInner + "'"
			if st.TimeoutSec > 0 {
				cmd = "timeout " + strconv.Itoa(st.TimeoutSec) + " " + cmd
			}
			if st.Sudo {
				cmd = "sudo " + cmd
			}
			col.add(taskID, t.IP, "dsl", prefix+cmd, "", "", true)
			tries := 1 + req.Options.Retry
			interval := time.Duration(req.Options.RetryIntervalSec) * time.Second
			var runErr error
			for attempt := 1; attempt <= tries; attempt++ {
				out, rErr := helper.RunCommand(prefix + cmd)
				runErr = rErr
				if runErr == nil {
					_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"attempt": attempt, "message": "执行成功", "updated_at": time.Now()})
					s.appendTargetLog(ctx, taskID, t.IP, "run", true, "attempt="+strconv.Itoa(attempt))
					col.add(taskID, t.IP, "run", prefix+cmd, out, "", true)
					break
				}
				_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"attempt": attempt, "message": runErr.Error(), "updated_at": time.Now(), "last_error": runErr.Error()})
				s.appendTargetLog(ctx, taskID, t.IP, "run", false, runErr.Error())
				col.add(taskID, t.IP, "run", prefix+cmd, out, errString(runErr), false)
				if attempt < tries && interval > 0 {
					time.Sleep(interval)
				}
			}
			if runErr != nil {
				if strings.ToLower(strings.TrimSpace(st.OnError)) != "continue" {
					tt := time.Now()
					_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "failed", "ended_at": &tt, "updated_at": time.Now()})
					s.flushCollector(ctx, col)
					end := time.Now()
					dur := end.Sub(start).Seconds()
					_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"duration": dur})
					return
				}
			}
		}
		completed[st.Name] = true
	}
	end := time.Now()
	dur := end.Sub(start).Seconds()
	_ = s.repo.UpdateTarget(ctx, taskID, t.IP, map[string]any{"status": "completed", "message": "完成", "ended_at": &end, "duration": dur, "updated_at": time.Now()})
	s.appendTargetLog(ctx, taskID, t.IP, "completed", true, "")
	col.add(taskID, t.IP, "target.completed", "", "", "", true)
	s.flushCollector(ctx, col)
}

func (s *Service) appendTargetLog(ctx context.Context, taskID, ip, phase string, ok bool, detail string) {
	t, err := s.repo.FindTarget(ctx, taskID, ip)
	if err != nil {
		return
	}
	var arr []map[string]any
	if len(t.Logs) > 0 {
		_ = json.Unmarshal(t.Logs, &arr)
	}
	arr = append(arr, map[string]any{"time": time.Now().Format(time.RFC3339), "phase": phase, "ok": ok, "detail": detail})
	b, _ := json.Marshal(arr)
	_ = s.repo.UpdateTarget(ctx, taskID, ip, map[string]any{"logs": datatypes.JSON(b)})

}

func (s *Service) appendExecLog(ctx context.Context, taskID, ip, phase, cmd, stdout, stderr string, ok bool) {
	if ok {
		if phase != "connect" && phase != "run" && phase != "task.completed" {
			return
		}
	}
	if err := s.repo.CreateLog(ctx, &repo.TaskExecLog{TaskID: taskID, ServerIP: ip, Phase: phase, Command: cmd, Stdout: stdout, Stderr: stderr, Ok: ok}); err != nil {
		if appLogger.L() != nil {
			appLogger.L().Error("task exec log write failed", zap.String("task_id", taskID), zap.String("ip", ip), zap.String("phase", phase), zap.Error(err))
		}
	}
}

func errString(e error) string {
	if e == nil {
		return ""
	}
	return e.Error()
}

func defaultStepTimeout(sec int) time.Duration {
	if sec > 0 {
		return time.Duration(sec) * time.Second
	}
	return 10 * time.Second
}
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func shellQuoteSingle(s string) string {
	s = strings.ReplaceAll(s, "'", "'\\''")
	return s
}
func genTaskID() string {
    now := time.Now().UTC()
    var b [8]byte
    _, _ = rand.Read(b[:])
    return "task_" + now.Format("20060102150405") + "_" + hex.EncodeToString(b[:])
}
