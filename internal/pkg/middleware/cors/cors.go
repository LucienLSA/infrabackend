package cors

import (
	"net/http"
	"strconv"
	"strings"

	"aidoc-backend/internal/pkg/config"

	"github.com/gin-gonic/gin"
)

func CORS(cfg config.CORSConfig) gin.HandlerFunc {
	allowedOrigins := toSet(cfg.AllowedOrigins)
	allowedMethods := strings.Join(nonEmpty(cfg.AllowedMethods, []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}), ", ")
	allowedHeaders := strings.Join(nonEmpty(cfg.AllowedHeaders, []string{"Authorization", "Content-Type", "X-Requested-With", "X-Request-ID"}), ", ")
	exposedHeaders := strings.Join(cfg.ExposedHeaders, ", ")
	maxAge := int(cfg.MaxAge.Seconds())

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if contains(allowedOrigins, "*") || contains(allowedOrigins, origin) {
				c.Header("Access-Control-Allow-Origin", origin)
			}
			if cfg.AllowCredentials {
				c.Header("Access-Control-Allow-Credentials", "true")
			}
			if exposedHeaders != "" {
				c.Header("Access-Control-Expose-Headers", exposedHeaders)
			}
		}

		if c.Request.Method == http.MethodOptions {
			c.Header("Access-Control-Allow-Methods", allowedMethods)
			c.Header("Access-Control-Allow-Headers", allowedHeaders)
			if maxAge > 0 {
				c.Header("Access-Control-Max-Age", strconv.Itoa(maxAge))
			}
			c.Status(http.StatusNoContent)
			c.Abort()
			return
		}
		c.Next()
	}
}

func toSet(items []string) map[string]struct{} {
	m := make(map[string]struct{}, len(items))
	for _, it := range items {
		if s := strings.TrimSpace(it); s != "" {
			m[s] = struct{}{}
		}
	}
	return m
}

func contains(m map[string]struct{}, s string) bool {
	_, ok := m[s]
	return ok
}

func nonEmpty(v []string, d []string) []string {
	if len(v) == 0 {
		return d
	}
	return v
}

// no-op helpers removed
