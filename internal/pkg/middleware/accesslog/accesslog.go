package accesslog

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	authmw "aidoc-backend/internal/pkg/middleware/auth"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *bodyLogWriter) Write(b []byte) (int, error) {
	if w.body != nil {
		_, _ = w.body.Write(b)
	}
	return w.ResponseWriter.Write(b)
}

func (w *bodyLogWriter) WriteString(s string) (int, error) {
	if w.body != nil {
		_, _ = w.body.WriteString(s)
	}
	return w.ResponseWriter.WriteString(s)
}

// AccessLogger 记录统一的访问日志（含业务码与认证上下文）。
func AccessLogger(logger *zap.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()

		blw := &bodyLogWriter{ResponseWriter: ctx.Writer, body: bytes.NewBuffer(nil)}
		ctx.Writer = blw

		ctx.Next()

		latency := time.Since(start)

		// 基础 HTTP 与网络信息
		method := ctx.Request.Method
		path := ctx.Request.URL.Path
		route := ctx.FullPath()
		if route == "" {
			route = path
		}
		status := ctx.Writer.Status()
		query := ctx.Request.URL.RawQuery
		ua := ctx.GetHeader("User-Agent")
		referer := ctx.GetHeader("Referer")
		contentType := ctx.GetHeader("Content-Type")
		clientIP := ctx.ClientIP()
		forwardedFor := ctx.GetHeader("X-Forwarded-For")
		reqLen := ctx.Request.ContentLength
		bodyBytes := blw.body.Len()
		requestID := ctx.GetString("X-Request-ID")

		// 认证信息
		username := ""
		roles := []string{}
		if u, ok := authmw.CurrentUser(ctx); ok {
			username = u.Username
			roles = u.Roles
		}

		// 令牌指纹（默认记录指纹而非完整令牌）
		tokenHeader := ctx.GetHeader("Authorization")
		token := tokenHeader
		lower := strings.ToLower(tokenHeader)
		if strings.HasPrefix(lower, "bearer ") {
			token = tokenHeader[7:]
		}
		tokenFP := ""
		if token != "" {
			sum := sha256.Sum256([]byte(token))
			tokenFP = hex.EncodeToString(sum[:])
			if len(tokenFP) > 8 {
				tokenFP = tokenFP[:8]
			}
		}

		// 业务码与消息
		var bizCode int
		var bizErr string
		var bizMsg string
		if bodyBytes > 0 {
			var br struct {
				Code int    `json:"code"`
				Err  string `json:"err"`
				Msg  string `json:"msg"`
			}
			if json.Unmarshal(blw.body.Bytes(), &br) == nil {
				bizCode = br.Code
				bizErr = br.Err
				bizMsg = br.Msg
			}
		}

		// gin 错误栈
		ginErrors := ctx.Errors.ByType(gin.ErrorTypeAny).String()

		// 格式化多行可读消息（开发观察友好）
		pretty := buildPrettyMessage(method, path, route, status, latency, clientIP, requestID, username, bizCode, bizMsg)

		// 结构化日志输出（字段分组）
		fields := []zap.Field{
			zap.String("http.method", method),
			zap.String("http.path", path),
			zap.String("http.route", route),
			zap.Int("http.status", status),
			zap.Float64("http.latency_ms", float64(latency)/float64(time.Millisecond)),
			zap.String("http.user_agent", ua),
			zap.String("http.referer", referer),
			zap.String("http.content_type", contentType),
			zap.String("http.query", query),
			zap.Int("http.body_bytes", bodyBytes),
			zap.Int64("http.request_length", reqLen),

			zap.String("net.client_ip", clientIP),
			zap.String("net.forwarded_for", forwardedFor),

			zap.String("trace.request_id", requestID),

			zap.String("auth.user", username),
			zap.Strings("auth.roles", roles),
			zap.String("auth.token_fp", tokenFP),

			zap.Int("biz.code", bizCode),
			zap.String("biz.err", bizErr),
			zap.String("biz.msg", bizMsg),
		}

		if ginErrors != "" {
			fields = append(fields, zap.String("error.gin_errors", ginErrors))
		}

		logger.Info(pretty, fields...)
	}
}

func buildPrettyMessage(method, path, route string, status int, latency time.Duration, clientIP, requestID, username string, bizCode int, bizMsg string) string {
	var b strings.Builder
	b.WriteString("[http_request]\n")
	b.WriteString("  http.method=")
	b.WriteString(method)
	b.WriteString("\n  http.path=")
	b.WriteString(path)
	b.WriteString("\n  http.route=")
	b.WriteString(route)
	b.WriteString("\n  http.status=")
	b.WriteString(strconv.Itoa(status))
	b.WriteString("\n  http.latency_ms=")
	b.WriteString(fmt.Sprintf("%.2f", float64(latency)/float64(time.Millisecond)))
	b.WriteString("\n  net.client_ip=")
	b.WriteString(clientIP)
	b.WriteString("\n  trace.request_id=")
	b.WriteString(requestID)
	b.WriteString("\n  auth.user=")
	b.WriteString(username)
	b.WriteString("\n  biz.code=")
	b.WriteString(strconv.Itoa(bizCode))
	if bizMsg != "" {
		b.WriteString(" biz.msg=")
		b.WriteString(bizMsg)
	}
	return b.String()
}
