package auth

import (
	"strconv"
	"strings"

	authmw "aidoc-backend/internal/pkg/middleware/auth"
	"aidoc-backend/internal/pkg/response"
	"aidoc-backend/internal/service/auth"

	"github.com/gin-gonic/gin"
)

// AuthHandler 负责认证相关路由。
type AuthHandler struct {
	svc *auth.Service
}

// NewAuthHandler 创建认证处理器。
func NewAuthHandler(svc *auth.Service) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// LoginRequest 表示登录请求体。
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	DeviceId string `json:"deviceId"`
}

// Login 处理登录请求。
func (h *AuthHandler) Login(ctx *gin.Context) {
	var req LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "参数错误")
		return
	}

	ua := ctx.GetHeader("User-Agent")
	ip := ctx.ClientIP()
	tokens, err := h.svc.Login(ctx.Request.Context(), req.Username, req.Password, req.DeviceId, ua, ip)
	if err != nil {
		if err == auth.ErrInvalidCredentials {
			response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "用户名或密码错误")
			return
		}
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "登录失败")
		return
	}

	response.Ok(ctx, gin.H{
		"accessToken":      tokens.AccessToken,
		"accessExpiresIn":  tokens.AccessExpiresIn,
		"refreshToken":     tokens.RefreshToken,
		"refreshExpiresIn": tokens.RefreshExpiresIn,
		"jti":              tokens.JTI,
	})
}

// Refresh 返回新的访问 token。
func (h *AuthHandler) Refresh(ctx *gin.Context) {
	header := ctx.GetHeader("Authorization")
	token := header
	lower := strings.ToLower(header)
	if strings.HasPrefix(lower, "bearer ") {
		token = header[7:]
	}
	if strings.TrimSpace(token) == "" {
		if ck, err := ctx.Cookie("refresh_token"); err == nil && strings.TrimSpace(ck) != "" {
			token = ck
		}
	}
	deviceId := strings.TrimSpace(ctx.Query("deviceId"))
	ua := ctx.GetHeader("User-Agent")
	ip := ctx.ClientIP()
	tokens, err := h.svc.Refresh(ctx.Request.Context(), token, deviceId, ua, ip)
	if err != nil {
		if err == auth.ErrInvalidCredentials {
			response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "刷新令牌无效")
			return
		}
		response.ErrWithMsg(ctx, response.ErrorCodeConflictRes, err.Error(), "刷新冲突")
		return
	}
	response.Ok(ctx, gin.H{
		"accessToken":      tokens.AccessToken,
		"accessExpiresIn":  tokens.AccessExpiresIn,
		"refreshToken":     tokens.RefreshToken,
		"refreshExpiresIn": tokens.RefreshExpiresIn,
		"jti":              tokens.JTI,
	})
}

// Logout 处理登出请求。
func (h *AuthHandler) Logout(ctx *gin.Context) {
	header := ctx.GetHeader("Authorization")
	token := header
	lower := strings.ToLower(header)
	if strings.HasPrefix(lower, "bearer ") {
		token = header[7:]
	}
	deviceId := strings.TrimSpace(ctx.Query("deviceId"))
	h.svc.LogoutWithDevice(ctx.Request.Context(), token, deviceId)
	response.Ok(ctx, gin.H{"message": "登出成功"})
}

// Me 返回当前用户基础信息。
func (h *AuthHandler) Me(ctx *gin.Context) {
	user, ok := authmw.CurrentUser(ctx)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "访问令牌无效")
		return
	}
	response.Ok(ctx, gin.H{"username": user.Username})
}

// UserInfo 返回用户详情。
func (h *AuthHandler) UserInfo(ctx *gin.Context) {
	user, ok := authmw.CurrentUser(ctx)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "访问令牌无效")
		return
	}
	response.Ok(ctx, user)
}

type UserCreateRequest struct {
	Username string   `json:"username" binding:"required"`
	Password string   `json:"password" binding:"required"`
	Nickname string   `json:"nickname"`
	Remark   string   `json:"remark"`
	Roles    []string `json:"roles"`
}

func (h *AuthHandler) UsersCreate(ctx *gin.Context) {
	actor, ok := authmw.CurrentUser(ctx)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "访问令牌无效")
		return
	}
	var req UserCreateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "参数错误")
		return
	}
	id, err := h.svc.CreateUser(actor, auth.CreateUserInput{Username: req.Username, Password: req.Password, Nickname: req.Nickname, Remark: req.Remark, Roles: req.Roles})
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, err.Error(), "创建失败")
		return
	}
	response.Ok(ctx, gin.H{"id": id})
}

type UserUpdateRequest struct {
	Password string   `json:"password"`
	Nickname string   `json:"nickname"`
	Remark   string   `json:"remark"`
	Status   *int     `json:"status"`
	Roles    []string `json:"roles"`
}

func (h *AuthHandler) UsersUpdate(ctx *gin.Context) {
	actor, ok := authmw.CurrentUser(ctx)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "访问令牌无效")
		return
	}
	idStr := ctx.Param("id")
	id64, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "参数错误")
		return
	}
	var req UserUpdateRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "参数错误")
		return
	}
	if err := h.svc.UpdateUser(actor, id64, auth.UpdateUserInput{Password: req.Password, Nickname: req.Nickname, Remark: req.Remark, Status: req.Status, Roles: req.Roles}); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, err.Error(), "更新失败")
		return
	}
	response.Ok(ctx, gin.H{"id": id64})
}

func (h *AuthHandler) UsersDelete(ctx *gin.Context) {
	actor, ok := authmw.CurrentUser(ctx)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "访问令牌无效")
		return
	}
	idStr := ctx.Param("id")
	id64, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "参数错误")
		return
	}
	if err := h.svc.DeleteUser(actor, id64); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, err.Error(), "删除失败")
		return
	}
	response.Ok(ctx, gin.H{"id": id64})
}

func (h *AuthHandler) UsersList(ctx *gin.Context) {
	actor, ok := authmw.CurrentUser(ctx)
	if !ok {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, "", "访问令牌无效")
		return
	}
	username := ctx.Query("username")
	items, err := h.svc.ListUsers(actor, username)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeBadAccess, err.Error(), "查询失败")
		return
	}
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := strings.TrimSpace(pageStr) != "" || strings.TrimSpace(sizeStr) != ""
	var page, size int
	if hasPage {
		page, _ = strconv.Atoi(pageStr)
		size, _ = strconv.Atoi(sizeStr)
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 20
		}
	}
	total := len(items)
	ctx.Header("X-Total-Count", strconv.Itoa(total))
	if !hasPage {
		response.Ok(ctx, items)
		return
	}
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	response.Ok(ctx, items[start:end])
}
