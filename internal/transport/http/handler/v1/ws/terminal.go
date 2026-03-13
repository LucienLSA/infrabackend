package ws

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type TerminalService interface {
	Serve(conn *websocket.Conn, ip string, rows, cols int) error
}

type TerminalHandler struct {
	svc TerminalService
}

func NewTerminalHandler(svc TerminalService) *TerminalHandler { return &TerminalHandler{svc: svc} }

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func (h *TerminalHandler) Handle(ctx *gin.Context) {
	ip := ctx.Query("ip")
	if ip == "" {
		ctx.AbortWithStatusJSON(400, gin.H{"code": 400, "data": nil, "err": "", "msg": "缺少参数 ip"})
		return
	}
	rows, _ := strconv.Atoi(ctx.DefaultQuery("rows", "40"))
	cols, _ := strconv.Atoi(ctx.DefaultQuery("cols", "120"))
	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		ctx.AbortWithStatusJSON(500, gin.H{"code": 500, "data": nil, "err": err.Error(), "msg": "升级连接失败"})
		return
	}
	conn.SetReadLimit(1 << 20)
	conn.SetReadDeadline(time.Now().Add(90 * time.Second))
	conn.SetPongHandler(func(string) error { conn.SetReadDeadline(time.Now().Add(90 * time.Second)); return nil })
	go func() {
		_ = h.svc.Serve(conn, ip, rows, cols)
	}()
}
