package fld

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	flddomain "aidoc-backend/internal/domain/gpu/fld"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/response"
	"aidoc-backend/internal/pkg/ssh"
	fldsvc "aidoc-backend/internal/service/gpu/fld"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

type Handler struct {
	svc *fldsvc.Service
	cfg config.SSHConfig
}

func NewHandler(s *fldsvc.Service, cfg config.SSHConfig) *Handler { return &Handler{svc: s, cfg: cfg} }

func (h *Handler) Start(ctx *gin.Context) {
	var req flddomain.StartRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "参数错误")
		return
	}
	t, err := h.svc.Start(ctx.Request.Context(), req)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "启动失败")
		return
	}
	response.Ok(ctx, t)
}

func (h *Handler) Get(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := h.svc.Get(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "未找到任务")
		return
	}
	response.Ok(ctx, t)
}

func (h *Handler) List(ctx *gin.Context) {
	items := h.svc.List(ctx.Request.Context())
	id := strings.TrimSpace(ctx.Query("id"))
	search := strings.ToLower(strings.TrimSpace(ctx.Query("search")))
	filtered := make([]*flddomain.Task, 0, len(items))
	for _, it := range items {
		if id != "" && it.ID != id {
			continue
		}
		if search != "" {
			if !strings.Contains(strings.ToLower(it.IP), search) && !strings.Contains(strings.ToLower(it.Status), search) {
				continue
			}
		}
		filtered = append(filtered, it)
	}
	total := len(filtered)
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
			size = 10
		}
	}
	ctx.Header("X-Total-Count", strconv.Itoa(total))
	if !hasPage {
		response.Ok(ctx, filtered)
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
	response.Ok(ctx, filtered[start:end])
}

func (h *Handler) Cancel(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := h.svc.Cancel(ctx.Request.Context(), id)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "取消失败")
		return
	}
	response.Ok(ctx, t)
}

func (h *Handler) Status(ctx *gin.Context) { response.Ok(ctx, h.svc.Status(ctx.Request.Context())) }

var upgrader = websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

func (h *Handler) WS(ctx *gin.Context) {
	id := ctx.Param("id")
	t, err := h.svc.Get(ctx.Request.Context(), id)
	if err != nil {
		ctx.Status(http.StatusNotFound)
		return
	}
	conn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		ctx.Status(http.StatusBadRequest)
		return
	}
	defer conn.Close()
	offset := 0
	cfg := h.cfg.Resolve(t.IP)
	client := ssh.NewClient(cfg)
	defer client.Close()
	if err := client.Connect(); err != nil {
		_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"error","message":"`+err.Error()+`"}`))
		return
	}
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	for range ticker.C {
		cmd := "bash -lc 'if [ -f " + t.LogPath + " ]; then tail -n +" + strconv.Itoa(offset+1) + " " + t.LogPath + "; fi'"
		out, _ := client.Run(cmd)
		lines := strings.Split(out, "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"log","line":"`+escape(line)+`"}`))
			offset++
		}
		if t.Status == "completed" || t.Status == "failed" || t.Status == "cancelled" {
			_ = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"status","status":"`+t.Status+`"}`))
			return
		}
	}
}

func escape(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "\"", "\\\"")
	return s
}
