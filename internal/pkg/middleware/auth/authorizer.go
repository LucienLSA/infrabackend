package authmw

import (
	"encoding/base64"
	"strings"

	"aidoc-backend/internal/pkg/config"
	svcAuth "aidoc-backend/internal/service/auth"
	"github.com/gin-gonic/gin"
)

func AuthChain(cfg *config.Config, authSvc *svcAuth.Service) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		fp := ctx.FullPath()
		method := strings.ToUpper(ctx.Request.Method)
		if isPublic(cfg.Auth.Public, fp, method) {
			ctx.Next()
			return
		}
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
			ctx.AbortWithStatusJSON(401, gin.H{"code": 401, "data": nil, "err": "", "msg": "未提供认证信息"})
			return
		}
		user, ok := authSvc.Verify(token)
		if !ok {
			ctx.AbortWithStatusJSON(401, gin.H{"code": 401, "data": nil, "err": "", "msg": "访问令牌无效"})
			return
		}
		if !authorized(cfg.Auth.Policy, fp, method, user.Roles) {
			ctx.AbortWithStatusJSON(403, gin.H{"code": 403, "data": nil, "err": "", "msg": "无访问权限"})
			return
		}
		ctx.Set(contextUserKey, user)
		ctx.Next()
	}
}

func isPublic(routes []config.AuthPublicRoute, fullPath, method string) bool {
	for _, r := range routes {
		if matchMethod(r.Method, method) && matchPath(r.Path, fullPath) {
			return true
		}
	}
	return false
}

func authorized(rules []config.AuthPolicyRule, fullPath, method string, roles []string) bool {
	if len(rules) == 0 {
		return false
	}
	for _, r := range roles {
		if r == "admin" {
			return true
		}
	}
	for _, rule := range rules {
		if matchMethod(rule.Method, method) && matchPath(rule.Path, fullPath) {
			if len(rule.RequiredRoles) == 0 {
				return true
			}
			for _, need := range rule.RequiredRoles {
				for _, have := range roles {
					if have == need {
						return true
					}
				}
			}
			return false
		}
	}
	return false
}

func matchMethod(expect, actual string) bool {
	return expect == "*" || strings.ToUpper(expect) == actual
}

func matchPath(expect, actual string) bool {
	if expect == "*" {
		return true
	}
	if strings.HasSuffix(expect, "/*") {
		prefix := strings.TrimSuffix(expect, "/*")
		return strings.HasPrefix(actual, prefix)
	}
	return expect == actual
}
