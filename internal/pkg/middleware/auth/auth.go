package authmw

import (
	"encoding/base64"
	"strings"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/response"
	svcAuth "aidoc-backend/internal/service/auth"

	"github.com/gin-gonic/gin"
)

const contextUserKey = "currentUser"

// AuthGuard 校验 Bearer Token 并写入上下文。
func AuthGuard(authSvc *svcAuth.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token := extractBearer(ctx.GetHeader("Authorization"))
		if token == "" {
			at := strings.TrimSpace(ctx.Query("access_token"))
			if at != "" {
				token = at
			}
		}
		if token == "" {
			q := strings.TrimSpace(ctx.Query("token"))
			if q != "" {
				token = q
			}
		}
		if token == "" {
			sp := strings.TrimSpace(ctx.GetHeader("Sec-WebSocket-Protocol"))
			if sp != "" {
				parts := strings.Split(sp, ",")
				for _, p := range parts {
					s := strings.TrimSpace(p)
					if strings.HasPrefix(strings.ToLower(s), "bearer-") {
						raw := s[len("bearer-"):]
						if b, err := base64.StdEncoding.DecodeString(raw); err == nil {
							token = string(b)
							break
						}
						token = raw
						break
					}
					if strings.HasPrefix(strings.ToLower(s), "bearer ") {
						token = strings.TrimSpace(s[7:])
						break
					}
				}
			}
		}
		if token == "" {
			if ck, err := ctx.Cookie("token"); err == nil && strings.TrimSpace(ck) != "" {
				token = ck
			}
		}
		if token == "" {
			ctx.AbortWithStatusJSON(401, gin.H{"code": int(response.ErrorCodeBadAccess), "data": nil, "err": "", "msg": "未提供认证信息"})
			return
		}

		user, ok := authSvc.Verify(token)
		if !ok {
			ctx.AbortWithStatusJSON(401, gin.H{"code": int(response.ErrorCodeBadAccess), "data": nil, "err": "", "msg": "访问令牌无效"})
			return
		}

		ctx.Set(contextUserKey, user)
		ctx.Next()
	}
}

// CurrentUser 返回中间件注入的用户信息。
func CurrentUser(ctx *gin.Context) (config.AuthUser, bool) {
	user, ok := ctx.Get(contextUserKey)
	if !ok {
		return config.AuthUser{}, false
	}
	info, ok := user.(config.AuthUser)
	if !ok {
		return config.AuthUser{}, false
	}
	return info, true
}

func extractBearer(header string) string {
	if header == "" {
		return ""
	}
	lower := strings.ToLower(header)
	if strings.HasPrefix(lower, "bearer ") {
		return header[7:]
	}
	return header
}
