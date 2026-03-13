package ws

import (
	"net/http"
	"time"

	wspkg "aidoc-backend/internal/pkg/ws"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type AlertsHandler struct{ hub *wspkg.AlertHub }

func NewAlertsHandler(h *wspkg.AlertHub) *AlertsHandler { return &AlertsHandler{hub: h} }

var alertsUpgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func (h *AlertsHandler) Handle(ctx *gin.Context) {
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
	conn, err := alertsUpgrader.Upgrade(ctx.Writer, ctx.Request, respHeader)
	if err != nil {
		ctx.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"code": http.StatusBadRequest, "data": nil, "err": err.Error(), "msg": "升级连接失败"})
		return
	}
	conn.SetReadLimit(1 << 20)
	conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error { conn.SetReadDeadline(time.Now().Add(90 * time.Second)); return nil })
	client := wspkg.NewClient(conn)
	h.hub.Register(client)
	go client.WritePump()
	go client.ReadPump(h.hub)
}
