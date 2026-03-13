package storageserver

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	storagedomain "aidoc-backend/internal/domain/storage"
	"aidoc-backend/internal/pkg/response"
	storagesvc "aidoc-backend/internal/service/storage/server"

	"github.com/gin-gonic/gin"
)

// StorageHandler 负责存储服务器接口。
type StorageHandler struct {
	svc *storagesvc.Service
}

// NewStorageHandler 创建处理器。
func NewStorageHandler(svc *storagesvc.Service) *StorageHandler {
	return &StorageHandler{svc: svc}
}

// List 返回存储服务器列表。
func (h *StorageHandler) List(ctx *gin.Context) {
	items, err := h.svc.List(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取存储服务器数据失败")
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
	filtered := make([]storagedomain.Server, 0, len(items))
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
        response.Ok(ctx, gin.H{"servers": filtered, "total": total})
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
    response.Ok(ctx, gin.H{"servers": filtered[start:end], "total": total, "page": page, "page_size": size})
}

// Stats 返回统计。
func (h *StorageHandler) Stats(ctx *gin.Context) {
	stats, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取存储服务器统计失败")
		return
	}
	response.Ok(ctx, stats)
}

// Details 返回单台详情。
func (h *StorageHandler) Details(ctx *gin.Context) {
    raw := strings.TrimSpace(ctx.Param("id"))
    if raw == "" {
        response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, "", "无效的服务器ID")
        return
    }
    if id, err := strconv.Atoi(raw); err == nil {
        data, derr := h.svc.Details(ctx.Request.Context(), id)
        if derr != nil {
            if derr == storagesvc.ErrNotFound {
                response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "未找到服务器")
                return
            }
            response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, derr.Error(), "获取存储服务器详情失败")
            return
        }
        response.Ok(ctx, data)
        return
    }
    data, err := h.svc.DetailsByIP(ctx.Request.Context(), raw)
    if err != nil {
        if err == storagesvc.ErrNotFound {
            response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, "", "未找到服务器")
            return
        }
        response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取存储服务器详情失败")
        return
    }
    response.Ok(ctx, data)
}

// 自注册：在包初始化时登记当前模块的路由。
// 提醒：新增接口时在此处补充，不要忘记。
// 路由注册由模块进行

// Refresh 刷新状态。
func (h *StorageHandler) Refresh(ctx *gin.Context) {
	result, err := h.svc.Refresh(ctx.Request.Context(), ctx.Query("id"))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "刷新存储服务器状态失败")
		return
	}
	response.Ok(ctx, result)
}

func (h *StorageHandler) RefreshStream(ctx *gin.Context) {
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
