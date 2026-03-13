package scheduler

import (
    "aidoc-backend/internal/app"
    envrepo "aidoc-backend/internal/repo/envcheck"
    notifyrepo "aidoc-backend/internal/repo/notify"
    schedlogrepo "aidoc-backend/internal/repo/schedulerlogs"
    tasksrepo "aidoc-backend/internal/repo/tasks"
    envsvc "aidoc-backend/internal/service/envcheck/server"
    notifysvc "aidoc-backend/internal/service/notify"
    "context"
    "encoding/json"
    "fmt"
    "runtime"
    "strings"
    "sync"
    "time"

    "go.uber.org/zap"
)

type Service struct {
    ctx *app.Context
}

func NewService(ctx *app.Context) *Service { return &Service{ctx: ctx} }

func (s *Service) Start() {
    notifier := notifysvc.NewService(&s.ctx.Config.Notifications)
    nrepo := notifyrepo.NewRepository(s.ctx.DB.DB())
    notifier.BindRepository(nrepo)
    svc := envsvc.NewService(s.ctx.DB, s.ctx.Config.User.DefaultName, s.ctx.Config.SSH, nil, notifier)
    repo := envrepo.NewRepository(s.ctx.DB.DB())
    tasksRepo := tasksrepo.NewRepository(s.ctx.DB.DB())
    m := s.ctx.DB.DB().Migrator()
    if !m.HasTable(&tasksrepo.TaskModel{}) {
        _ = s.ctx.DB.DB().AutoMigrate(&tasksrepo.TaskModel{}, &tasksrepo.TaskTarget{}, &tasksrepo.TaskExecLog{})
    }
    if !m.HasTable(&schedlogrepo.SchedulerEventModel{}) {
        _ = s.ctx.DB.DB().AutoMigrate(&schedlogrepo.SchedulerEventModel{})
    }

    run := func() {
        cfg := s.ctx.Config.Scheduler
        if !cfg.Enabled {
            if s.ctx.Log != nil {
                s.ctx.Log.Info("scheduler disabled, skip")
            }
            s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "scheduler_skip", Message: "disabled"})
            return
        }
        if s.ctx.Log != nil {
            s.ctx.Log.Info("envcheck run start", zap.String("server_type", cfg.ServerType))
        }
        s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "run_start", Message: "envcheck", ExtraJSON: s.extraJSON(map[string]any{"server_type": cfg.ServerType})})
        begin := time.Now()

        var ids []int
        if strings.TrimSpace(cfg.ServerType) != "" {
            rows, _, err := repo.ListServers(context.Background(), envrepo.Filters{ServerType: cfg.ServerType, Page: 1, PageSize: 1000})
            if err != nil || len(rows) == 0 {
                if s.ctx.Log != nil {
                    s.ctx.Log.Info("envcheck run completed", zap.Int("total", 0), zap.Int("pass", 0), zap.Int("fail", 0), zap.Int("error", 0))
                }
                s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "run_completed", ExtraJSON: s.extraJSON(map[string]any{"total": 0, "pass": 0, "fail": 0, "error": 0})})
                return
            }
            for _, r := range rows {
                ids = append(ids, r.ID)
            }
        } else {
            var err error
            ids, err = repo.ListServerIDs(context.Background())
            if err != nil || len(ids) == 0 {
                if s.ctx.Log != nil {
                    s.ctx.Log.Info("envcheck run completed", zap.Int("total", 0), zap.Int("pass", 0), zap.Int("fail", 0), zap.Int("error", 0))
                }
                s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "run_completed", ExtraJSON: s.extraJSON(map[string]any{"total": 0, "pass": 0, "fail": 0, "error": 0})})
                return
            }
        }
        if cfg.BatchSize > 0 && len(ids) > cfg.BatchSize {
            ids = ids[:cfg.BatchSize]
        }
        pass, fail, errc := 0, 0, 0
        effConc := cfg.MaxConcurrency
        if effConc <= 0 {
            effConc = runtime.NumCPU()
            if effConc < 2 {
                effConc = 2
            }
        }
        sem := make(chan struct{}, effConc)
        var wg sync.WaitGroup
        var mu sync.Mutex
        for _, id := range ids {
            sem <- struct{}{}
            wg.Add(1)
            sid := id
            go func() {
                defer func() { <-sem; wg.Done() }()
                s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "worker_start", ServerID: sid})
                r, _ := svc.ExecuteCheck(context.Background(), sid)
                st := strings.ToLower(strings.TrimSpace(r.Status))
                if s.ctx.Log != nil {
                    s.ctx.Log.Info("envcheck result", zap.Int("server_id", sid), zap.String("status", st), zap.String("message", r.Message))
                }
                s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "worker_result", ServerID: sid, Status: st, Message: r.Message})
                mu.Lock()
                if st == "pass" {
                    pass++
                } else if st == "fail" {
                    fail++
                } else {
                    errc++
                }
                mu.Unlock()
            }()
        }
        wg.Wait()
        endTime := time.Now()
        summary := map[string]any{"total": len(ids), "pass": pass, "fail": fail, "error": errc}
        summaryBytes, _ := json.Marshal(summary)
        if fail+errc > 0 {
            payloadBytes, _ := json.Marshal(map[string]any{"server_ids": ids, "server_type": s.ctx.Config.Scheduler.ServerType})
            taskID := fmt.Sprintf("envcheck-%d-%d", time.Now().UnixNano(), time.Now().Unix()%1000)
            _ = tasksRepo.Create(context.Background(), &tasksrepo.TaskModel{TaskID: taskID, Type: "envcheck", Name: "scheduled envcheck", StartedBy: "system", Status: "failed", Payload: string(payloadBytes), Result: string(summaryBytes), CreatedAt: begin, StartedAt: begin, UpdatedAt: endTime, CompletedAt: &endTime})
        }
        if s.ctx.Log != nil {
            s.ctx.Log.Info("envcheck run completed", zap.Int("total", len(ids)), zap.Int("pass", pass), zap.Int("fail", fail), zap.Int("error", errc))
        }
        s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "run_completed", ExtraJSON: string(summaryBytes)})
    }

    run()
    interval := s.ctx.Config.Scheduler.IntervalSeconds
    if interval <= 0 {
        interval = 60
    }
    ticker := time.NewTicker(time.Duration(interval) * time.Second)
    if s.ctx.Log != nil {
        s.ctx.Log.Info("scheduler started", zap.Int("interval_seconds", interval))
    }
    s.pushEvent(schedlogrepo.SchedulerEventModel{Time: time.Now(), Type: "scheduler_started", ExtraJSON: s.extraJSON(map[string]any{"interval_seconds": interval})})
    go func() {
        defer ticker.Stop()
        for range ticker.C {
            run()
        }
    }()
}

func (s *Service) pushEvent(m schedlogrepo.SchedulerEventModel) {
    repo := schedlogrepo.NewRepository(s.ctx.DB.DB())
    _ = repo.Create(context.Background(), &m)
}

func (s *Service) extraJSON(v map[string]any) string {
    b, _ := json.Marshal(v)
    return string(b)
}
