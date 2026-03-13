package health

import (
	"net/http"

	"aidoc-backend/internal/service/health"

	"github.com/gin-gonic/gin"
)

// HealthHandler 负责健康检查相关路由。
type HealthHandler struct {
	svc *health.Service
}

// NewHealthHandler 创建健康检查处理器。
func NewHealthHandler(svc *health.Service) *HealthHandler {
	return &HealthHandler{svc: svc}
}

// Root 返回根路径基础信息。
func (h *HealthHandler) Root(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, h.svc.Root())
}

func (h *HealthHandler) Status(ctx *gin.Context) {
	payload := h.svc.Status(ctx.Request.Context())
	ctx.JSON(http.StatusOK, payload)
}
