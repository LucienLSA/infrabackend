package tasks

import (
	"net/http"
	"time"

	"aidoc-backend/internal/service/tasks"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Handler struct{ svc *tasks.Service }

func NewHandler(s *tasks.Service) *Handler { return &Handler{svc: s} }

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func (h *Handler) Stream(ctx *gin.Context) {
	sp := ctx.GetHeader("Sec-WebSocket-Protocol")
	var chosen string
	if len(sp) > 0 {
		for _, s := range websocket.Subprotocols(ctx.Request) {
			if s == "authorization" {
				chosen = s
				break
			}
			if chosen == "" && len(s) > 0 {
				chosen = s
			}
		}
	}
	respHeader := http.Header{}
	if chosen != "" {
		respHeader.Set("Sec-WebSocket-Protocol", chosen)
	}
	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, respHeader)
	if err != nil {
		ctx.AbortWithStatusJSON(500, gin.H{"code": 500, "data": nil, "err": err.Error(), "msg": "升级连接失败"})
		return
	}
	conn.SetReadLimit(1 << 20)
	conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error { conn.SetReadDeadline(time.Now().Add(90 * time.Second)); return nil })
	ticker := time.NewTicker(3 * time.Second)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}()
	go func() {
		defer func() { ticker.Stop(); _ = conn.Close() }()
		for {
			select {
			case <-ticker.C:
				data, err := h.svc.ListLastWeek(ctx.Request.Context())
				if err == nil {
					_ = conn.WriteJSON(data)
				}
			case <-done:
				return
			}
		}
	}()
}
