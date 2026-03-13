package cpuserver

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	cpudomain "aidoc-backend/internal/domain/cpu/cpuserver"
	"aidoc-backend/internal/pkg/response"
	cpusvc "aidoc-backend/internal/service/cpu/cpuserver"

	"github.com/gin-gonic/gin"
)

// CPUHandler 负责 CPU 服务器接口。
type CPUHandler struct {
	svc *cpusvc.Service
}

// NewCPUHandler 创建处理器。
func NewCPUHandler(svc *cpusvc.Service) *CPUHandler {
	return &CPUHandler{svc: svc}
}

type testConnRequest struct {
	ID int    `json:"id"`
	IP string `json:"ip"`
}

// List 返回 CPU 服务器列表。
func (h *CPUHandler) List(ctx *gin.Context) {
	items, err := h.svc.List(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取CPU服务器数据失败")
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
	filtered := make([]cpudomain.Server, 0, len(items))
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

// Stats 返回统计信息。
func (h *CPUHandler) Stats(ctx *gin.Context) {
	stats, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取CPU服务器统计失败")
		return
	}
	response.Ok(ctx, stats)
}

// Details 返回服务器详情。
func (h *CPUHandler) Details(ctx *gin.Context) {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
		return
	}
	data, err := h.svc.Details(ctx.Request.Context(), id)
	if err != nil {
		if err == cpusvc.ErrNotFound {
			response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "未找到服务器")
			return
		}
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取服务器详情失败")
		return
	}
	response.Ok(ctx, data)
}

// Refresh 刷新服务器状态。
func (h *CPUHandler) Refresh(ctx *gin.Context) {
	result, err := h.svc.Refresh(ctx.Request.Context(), ctx.Query("id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "刷新CPU服务器状态失败")
		return
	}
	response.Ok(ctx, result)
}

func (h *CPUHandler) TestConnection(ctx *gin.Context) {
	var req testConnRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "请求参数错误")
		return
	}
	result, err := h.svc.TestConnection(ctx.Request.Context(), req.ID, req.IP)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "测试连接失败")
		return
	}
	response.Ok(ctx, result)
}

func (h *CPUHandler) RefreshStream(ctx *gin.Context) {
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
