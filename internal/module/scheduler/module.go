package scheduler

import (
	"aidoc-backend/internal/app"
	"aidoc-backend/internal/pkg/response"
	envrepo "aidoc-backend/internal/repo/envcheck"
	schedlogrepo "aidoc-backend/internal/repo/schedulerlogs"
	schedsvc "aidoc-backend/internal/service/scheduler"
	sh "aidoc-backend/internal/transport/http/handler/v1/scheduler"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Module struct{}

func newModule(ctx *app.Context) app.Module {
	schedRepo = schedlogrepo.NewRepository(ctx.DB.DB())
	schedsvc.NewService(ctx).Start()
	return &Module{}
}

func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	g := api.Group("/scheduler")
	h := sh.NewHandler(ctx.Config)
	g.PUT("/config", h.Update)
	g.GET("/logs", func(c *gin.Context) {
		page := 1
		pageSize := 200
		if s := strings.TrimSpace(c.Query("page")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				page = v
			}
		}
		if s := strings.TrimSpace(c.Query("page_size")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				pageSize = v
			}
		} else if s := strings.TrimSpace(c.Query("limit")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				pageSize = v
			}
		}
		sortBy := strings.TrimSpace(c.Query("sort_by"))
		order := strings.TrimSpace(c.Query("order"))
		repo := schedlogrepo.NewRepository(ctx.DB.DB())
		rows, total, err := repo.List(c.Request.Context(), schedlogrepo.Filters{}, page, pageSize, sortBy, order)
		if err != nil {
			response.Err(c, 500, err.Error())
			return
		}
		events := make([]schedEvent, 0, len(rows))
		for _, r := range rows {
			var extra map[string]any
			if strings.TrimSpace(r.ExtraJSON) != "" {
				_ = json.Unmarshal([]byte(r.ExtraJSON), &extra)
			}
			events = append(events, schedEvent{Time: r.Time, Type: r.Type, ServerID: r.ServerID, Status: r.Status, Message: r.Message, Extra: extra})
		}
		response.Ok(c, gin.H{"events": events, "page": page, "page_size": pageSize, "total": total, "total_pages": (int(total) + pageSize - 1) / pageSize})
	})
	g.GET("/results", func(c *gin.Context) {
		page := 1
		pageSize := 200
		var serverID int
		var status string
		var startStr, endStr string
		if s := strings.TrimSpace(c.Query("page")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				page = v
			}
		}
		if s := strings.TrimSpace(c.Query("page_size")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				pageSize = v
			}
		} else if s := strings.TrimSpace(c.Query("limit")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				pageSize = v
			}
		}
		if s := strings.TrimSpace(c.Query("server_id")); s != "" {
			if v, err := strconv.Atoi(s); err == nil && v > 0 {
				serverID = v
			}
		}
		status = strings.TrimSpace(c.Query("status"))
		startStr = strings.TrimSpace(c.Query("start"))
		endStr = strings.TrimSpace(c.Query("end"))
		var startTime, endTime time.Time
		if startStr != "" {
			if t, err := time.Parse(time.RFC3339, startStr); err == nil {
				startTime = t
			}
		}
		if endStr != "" {
			if t, err := time.Parse(time.RFC3339, endStr); err == nil {
				endTime = t
			}
		}
		repo := envrepo.NewRepository(ctx.DB.DB())
		filters := envrepo.HistoryFilters{Page: page, PageSize: pageSize}
		if serverID > 0 {
			filters.ServerID = serverID
		}
		if !startTime.IsZero() {
			filters.StartDate = startTime
		}
		if !endTime.IsZero() {
			filters.EndDate = endTime
		}
		rows, total, err := repo.ListHistory(c.Request.Context(), filters)
		if err != nil {
			response.Err(c, 500, err.Error())
			return
		}
		events := make([]schedEvent, 0, len(rows))
		for _, r := range rows {
			t := r.StartedAt
			if r.CompletedAt != nil {
				t = *r.CompletedAt
			}
			st := strings.TrimSpace(r.OverallResult)
			if status != "" && status != st {
				continue
			}
			msg := strings.TrimSpace(r.ErrorMessage)
			events = append(events, schedEvent{Time: t, Type: "envcheck_result", ServerID: r.ServerID, Status: st, Message: msg, Extra: r.CheckDetails})
		}
		response.Ok(c, gin.H{"events": events, "page": page, "page_size": pageSize, "total": total, "total_pages": (int(total) + pageSize - 1) / pageSize})
	})
}

// start legacy stub kept for backward compatibility
func start(ctx *app.Context) {}

func init() { app.RegisterFactory(newModule) }

type schedEvent struct {
	Time     time.Time      `json:"time"`
	Type     string         `json:"type"`
	ServerID int            `json:"server_id"`
	Status   string         `json:"status"`
	Message  string         `json:"message"`
	Extra    map[string]any `json:"extra"`
}

var schedRepo *schedlogrepo.Repository
