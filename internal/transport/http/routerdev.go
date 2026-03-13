package http

import (
	"aidoc-backend/internal/pkg/config"
	"encoding/json"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func RegisterDevRouter(router *gin.Engine, cfg *config.Config) {
	//开发环境登记路由
	if strings.ToLower(cfg.App.Env) == "dev" {
		type routeInfo struct {
			Method string `json:"method"`
			Path   string `json:"path"`
		}
		type payload struct {
			Routes      []routeInfo `json:"routes"`
			GeneratedAt string      `json:"generated_at"`
		}
		rs := router.Routes()
		infos := make([]routeInfo, 0, len(rs))
		for _, r := range rs {
			if !strings.HasPrefix(r.Path, "/api/") {
				continue
			}
			infos = append(infos, routeInfo{Method: r.Method, Path: r.Path})
		}
		data, _ := json.Marshal(payload{Routes: infos, GeneratedAt: time.Now().Format(time.RFC3339)})
		_ = os.MkdirAll("scripts", 0o755)
		_ = os.WriteFile("scripts/api.json", data, 0o644)
	}
}
