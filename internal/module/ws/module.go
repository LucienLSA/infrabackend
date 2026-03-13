package ws

import (
	"context"
	"encoding/json"
	"time"

	"aidoc-backend/internal/app"
	"aidoc-backend/internal/pkg/config"
	wshub "aidoc-backend/internal/pkg/ws"
	healthsvc "aidoc-backend/internal/service/health"
	systemsrv "aidoc-backend/internal/service/system"
	tasksvc "aidoc-backend/internal/service/tasks"
	wsterm "aidoc-backend/internal/service/ws"
	h "aidoc-backend/internal/transport/http/handler/v1/ws"

	"github.com/gin-gonic/gin"
)

type Module struct {
	terminal *h.TerminalHandler
	alerts   *h.AlertsHandler
	health   *healthsvc.Service
	system   *systemsrv.Service
	tasks    *tasksvc.Service
}

func newModule(ctx *app.Context) app.Module {
	var sshCfg config.SSHConfig
	if ctx != nil && ctx.Config != nil {
		sshCfg = ctx.Config.SSH
	}
	termSvc := wsterm.NewTerminalService(sshCfg)
	hub := wshub.NewHub()
	go hub.Run()
	health := healthsvc.NewService(ctx.Config, ctx.DB)
	system := systemsrv.NewService(ctx.DB, ctx.Config)
	tasks := tasksvc.NewService(ctx.DB, ctx.Config.SSH)
	m := &Module{terminal: h.NewTerminalHandler(termSvc), alerts: h.NewAlertsHandler(hub), health: health, system: system, tasks: tasks}
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			payload := m.health.Status(context.Background())
			b, _ := json.Marshal(map[string]any{"type": "health.status", "data": payload})
			hub.Publish(b)
		}
	}()
	go func() {
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			payload := m.system.Status(context.Background())
			b, _ := json.Marshal(map[string]any{"type": "system.status", "data": payload})
			hub.Publish(b)
		}
	}()
	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			data, err := m.tasks.ListLastWeek(context.Background())
			if err != nil {
				continue
			}
			b, _ := json.Marshal(map[string]any{"type": "tasks.status", "data": data})
			hub.Publish(b)
		}
	}()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			since := time.Now().Add(-3 * time.Second)
			data, err := m.tasks.ListUpdatedSince(context.Background(), since)
			if err == nil {
				b, _ := json.Marshal(map[string]any{"type": "tasks.update", "data": data})
				hub.Publish(b)
			}
		}
	}()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			since := time.Now().Add(-3 * time.Second)
			data, err := m.tasks.ListCompletedSince(context.Background(), since)
			if err == nil {
				b, _ := json.Marshal(map[string]any{"type": "tasks.complete", "data": data})
				hub.Publish(b)
			}
		}
	}()
	return m
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/ws")
	g.GET("/terminal", m.terminal.Handle)
	g.GET("/alerts", m.alerts.Handle)
}

func init() { app.RegisterFactory(newModule) }
