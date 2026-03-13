package system

import (
	"net/http"

	"aidoc-backend/internal/service/system"

	"github.com/gin-gonic/gin"
)

// SystemHandler 负责系统相关接口。
type SystemHandler struct {
	svc *system.Service
}

// NewSystemHandler 创建系统处理器。
func NewSystemHandler(svc *system.Service) *SystemHandler {
	return &SystemHandler{svc: svc}
}

func (h *SystemHandler) Status(ctx *gin.Context) {
	payload := h.svc.Status(ctx.Request.Context())
	ctx.JSON(http.StatusOK, payload)
}

// Menu 返回静态菜单。
func (h *SystemHandler) Menu(ctx *gin.Context) {
	ctx.JSON(200, h.svc.Menu())
}
