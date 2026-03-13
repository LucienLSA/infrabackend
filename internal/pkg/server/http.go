package server

import (
	"context"
	"net/http"
	"time"

	"aidoc-backend/internal/pkg/config"
)

// HTTPServer 封装 http.Server，便于统一启动与关闭。
type HTTPServer struct {
	srv *http.Server
}

// NewHTTPServer 创建 HTTPServer。
func NewHTTPServer(cfg *config.Config, handler http.Handler) *HTTPServer {
	return &HTTPServer{
		srv: &http.Server{
			Addr:         cfg.Addr(),
			Handler:      handler,
			ReadTimeout:  cfg.HTTP.ReadTimeout,
			WriteTimeout: cfg.HTTP.WriteTimeout,
			IdleTimeout:  cfg.HTTP.IdleTimeout,
		},
	}
}

// Start 启动 HTTP 服务。
func (s *HTTPServer) Start() error {
	return s.srv.ListenAndServe()
}

// Shutdown 优雅关闭 HTTP 服务。
func (s *HTTPServer) Shutdown(ctx context.Context) error {
	shutdownCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return s.srv.Shutdown(shutdownCtx)
}
