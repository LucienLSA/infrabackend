package menu

import (
	"aidoc-backend/internal/pkg/response"
	"github.com/gin-gonic/gin"
)

type MenuHandler struct{}

func NewMenuHandler() *MenuHandler { return &MenuHandler{} }

func (h *MenuHandler) All(ctx *gin.Context) {
	response.Ok(ctx, gin.H{"message": "此服务已经弃用，使用roles获取权限"})
}
