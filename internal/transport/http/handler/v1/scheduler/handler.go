package scheduler

import (
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/response"
	"strings"

	"github.com/gin-gonic/gin"
)

type Handler struct{ cfg *config.Config }

func NewHandler(cfg *config.Config) *Handler { return &Handler{cfg: cfg} }

type updateSchedulerRequest struct {
	Enabled         *bool  `json:"enabled"`
	BatchSize       *int   `json:"batch_size"`
	ServerType      string `json:"server_type"`
	IntervalSeconds *int   `json:"interval_seconds"`
	MaxConcurrency  *int   `json:"max_concurrency"`
}

func (h *Handler) Update(ctx *gin.Context) {
	var req updateSchedulerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	cur := &h.cfg.Scheduler
	if req.Enabled != nil {
		cur.Enabled = *req.Enabled
	}
	if req.BatchSize != nil {
		cur.BatchSize = *req.BatchSize
	}
	cur.ServerType = strings.TrimSpace(req.ServerType)
	if req.IntervalSeconds != nil {
		cur.IntervalSeconds = *req.IntervalSeconds
	}
	if req.MaxConcurrency != nil {
		cur.MaxConcurrency = *req.MaxConcurrency
	}
	response.Ok(ctx, gin.H{
		"enabled":          cur.Enabled,
		"batch_size":       cur.BatchSize,
		"server_type":      cur.ServerType,
		"interval_seconds": cur.IntervalSeconds,
		"max_concurrency":  cur.MaxConcurrency,
	})
}
