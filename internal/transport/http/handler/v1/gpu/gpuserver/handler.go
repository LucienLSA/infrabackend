package gpuserver

import (
	"aidoc-backend/internal/domain/gpu/gpuserver"
	"aidoc-backend/internal/pkg/response"
	gpusvc "aidoc-backend/internal/service/gpu/gpuserver"
	"context"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// Service 抽象以便测试注入。
type Service interface {
	List(ctx context.Context) ([]gpuserver.Server, error)
	Refresh(ctx context.Context, id string) (any, error)
	Stats(ctx context.Context) ([]gpuserver.Details, error)
	Details(ctx context.Context, id string) (gpuserver.Details, error)
	Init(ctx context.Context) map[string]any
}

// GPUHandler 负责 GPU 服务器接口。
type GPUHandler struct{ svc Service }

// NewGPUHandler 创建处理器。
func NewGPUHandler(svc *gpusvc.Service) *GPUHandler { return &GPUHandler{svc: svc} }

// List 返回 GPU 服务器列表。
func (h *GPUHandler) List(ctx *gin.Context) {
	items, err := h.svc.List(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取GPU服务器数据失败")
		return
	}
	id := ctx.Query("id")
	search := strings.ToLower(strings.TrimSpace(ctx.Query("search")))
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
			size = 20
		}
	}
	filtered := make([]gpuserver.Server, 0, len(items))
	for _, it := range items {
		if id != "" && it.ID != id {
			continue
		}
		if search != "" {
			if !strings.Contains(strings.ToLower(it.Name), search) && !strings.Contains(strings.ToLower(it.IP), search) {
				continue
			}
		}
		filtered = append(filtered, it)
	}
	total := len(filtered)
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

// Refresh 暂未实现，预留接口。
func (h *GPUHandler) Refresh(ctx *gin.Context) {
	result, err := h.svc.Refresh(ctx.Request.Context(), ctx.Query("id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "刷新 GPU 服务器状态失败")
		return
	}
	response.Ok(ctx, result)
}

// Stats 返回 GPU 服务器统计数据。
func (h *GPUHandler) Stats(ctx *gin.Context) {
	data, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取统计数据失败")
		return
	}
	response.Ok(ctx, data)
}

// Details 返回单个 GPU 服务器详细信息。
func (h *GPUHandler) Details(ctx *gin.Context) {
	id := ctx.Param("id")
	data, err := h.svc.Details(ctx.Request.Context(), id)
	if err != nil {
		msg := "获取服务器详细信息失败"
		code := response.ErrorCodeQueryRes
		if err.Error() == "not a GPU server" {
			code = response.ErrorCodeParameterInvalid
			msg = "该设备不是GPU服务器"
		}
		if err.Error() == "gpu server not found" {
			code = response.ErrorCodeNotFound
			msg = "设备不存在或已删除"
		}
		response.ErrWithMsg(ctx, code, err.Error(), msg)
		return
	}
	response.Ok(ctx, data)
}

// RefreshStream 流式刷新 GPU 服务器状态（SSE）。
func (h *GPUHandler) RefreshStream(ctx *gin.Context) {
	ctx.Header("Content-Type", "text/event-stream")
	ctx.Header("Cache-Control", "no-cache")
	ctx.Header("Connection", "keep-alive")
	start := time.Now().UTC().Format(time.RFC3339)
	ctx.SSEvent("start", gin.H{"timestamp": start})
	ctx.Stream(func(w io.Writer) bool {
		c := ctx.Request.Context()
		items, err := h.svc.List(c)
		if err != nil {
			ctx.SSEvent("error", gin.H{"error": err.Error()})
			return false
		}
		type job struct {
			idx          int
			id, name, ip string
		}
		type res struct {
			idx          int
			id, name, ip string
			err          error
		}
		jobs := make(chan job)
		results := make(chan res)
		workers := 10
		for w := 0; w < workers; w++ {
			go func() {
				for j := range jobs {
					_, e := h.svc.Refresh(c, j.id)
					results <- res{idx: j.idx, id: j.id, name: j.name, ip: j.ip, err: e}
				}
			}()
		}
		go func() {
			for i := range items {
				jobs <- job{idx: i, id: items[i].ID, name: items[i].Name, ip: items[i].IP}
			}
			close(jobs)
		}()
		success := 0
		fail := 0
		processed := 0
		total := len(items)
		for processed < total {
			r := <-results
			processed++
			if r.err != nil {
				fail++
				ctx.SSEvent("server_error", gin.H{"id": r.id, "name": r.name, "error": r.err.Error(), "progress": gin.H{"current": processed, "total": total, "success": success, "fail": fail}})
			} else {
				success++
				ctx.SSEvent("server_update", gin.H{"id": r.id, "name": r.name, "ip": r.ip, "progress": gin.H{"current": processed, "total": total, "success": success, "fail": fail}})
			}
		}
		ctx.SSEvent("finish", gin.H{"summary": gin.H{"total": total, "success": success, "fail": fail}, "timestamp": time.Now().UTC().Format(time.RFC3339)})
		return false
	})
	ctx.Status(http.StatusOK)
}

// Init 初始化GPU服务器模块。
func (h *GPUHandler) Init(ctx *gin.Context) {
	response.Ok(ctx, h.svc.Init(ctx.Request.Context()))
}
