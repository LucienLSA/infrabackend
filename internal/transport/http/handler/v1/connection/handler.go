package connection

import (
	"io"
	"strconv"

	connectiondomain "aidoc-backend/internal/domain/connection"
	"aidoc-backend/internal/pkg/response"
	connectionservice "aidoc-backend/internal/service/connection"

	"github.com/gin-gonic/gin"
)

// Handler 处理 connection-table HTTP 请求。
type Handler struct {
	svc *connectionservice.Service
}

// NewHandler 创建 handler。
func NewHandler(svc *connectionservice.Service) *Handler {
	return &Handler{svc: svc}
}

// Upload 解析 Excel/LLD 并写入数据库。
func (h *Handler) Upload(ctx *gin.Context) {
	file, err := ctx.FormFile("file")
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), "未找到上传文件")
		return
	}
	reader, err := file.Open()
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseRes, err.Error(), "读取上传文件失败")
		return
	}
	defer reader.Close()

	content, err := io.ReadAll(reader)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseRes, err.Error(), "读取文件内容失败")
		return
	}

	result, err := h.svc.Upload(ctx.Request.Context(), file.Filename, content)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeAddRes, err.Error(), "解析或保存失败")
		return
	}
	response.Ok(ctx, result)
}

// Connections 列出连接数据。
func (h *Handler) Connections(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := pageStr != "" || sizeStr != ""
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 20
		}
	} else {
		page = 1
		size = 0
	}
	filter := connectiondomain.ConnectionFilter{
		Page:   page,
		Size:   size,
		Search: ctx.Query("search"),
		Device: ctx.Query("device"),
	}
	result, err := h.svc.ListConnections(ctx.Request.Context(), filter)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取连接信息失败")
		return
	}
	response.Ok(ctx, result)
}

// Stats 返回统计。
func (h *Handler) Stats(ctx *gin.Context) {
	stats, err := h.svc.Stats(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取统计信息失败")
		return
	}
	response.Ok(ctx, stats)
}

// Clear 删除全部数据。
func (h *Handler) Clear(ctx *gin.Context) {
	if err := h.svc.Clear(ctx.Request.Context()); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeRemoveRes, err.Error(), "清空数据失败")
		return
	}
	response.Ok(ctx, "ok")
}

// ExportConnections 导出所有连接。
func (h *Handler) ExportConnections(ctx *gin.Context) {
	data, name, err := h.svc.ExportExcel(ctx.Request.Context(), "connections")
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "导出失败")
		return
	}
	response.Download(ctx, response.FileTypeXlsx, name, data)
}

// Ports 返回端口分页数据。
func (h *Handler) Ports(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := pageStr != "" || sizeStr != ""
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 20
		}
	} else {
		page = 1
		size = 0
	}
	filter := connectiondomain.ConnectionFilter{
		Page:   page,
		Size:   size,
		Search: ctx.Query("search"),
	}
	result, err := h.svc.ListPorts(ctx.Request.Context(), filter)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取端口信息失败")
		return
	}
	response.Ok(ctx, result)
}

// Cables 返回线缆分页数据。
func (h *Handler) Cables(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := pageStr != "" || sizeStr != ""
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 20
		}
	} else {
		page = 1
		size = 0
	}
	filter := connectiondomain.ConnectionFilter{
		Page:   page,
		Size:   size,
		Search: ctx.Query("search"),
	}
	result, err := h.svc.ListCables(ctx.Request.Context(), filter)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取线缆信息失败")
		return
	}
	response.Ok(ctx, result)
}

// Devices 返回设备分页数据。
func (h *Handler) Devices(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := pageStr != "" || sizeStr != ""
	page, _ := strconv.Atoi(pageStr)
	size, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if size <= 0 {
			size = 20
		}
	} else {
		page = 1
		size = 0
	}
	filter := connectiondomain.ConnectionFilter{
		Page:   page,
		Size:   size,
		Search: ctx.Query("search"),
	}
	result, err := h.svc.ListDevices(ctx.Request.Context(), filter)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取设备信息失败")
		return
	}
	response.Ok(ctx, result)
}

// ExportDevices 导出设备数据。
func (h *Handler) ExportDevices(ctx *gin.Context) {
	data, name, err := h.svc.ExportExcel(ctx.Request.Context(), "devices")
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "导出设备数据失败")
		return
	}
	response.Download(ctx, response.FileTypeXlsx, name, data)
}

// ExportPorts 导出端口信息。
func (h *Handler) ExportPorts(ctx *gin.Context) {
	data, name, err := h.svc.ExportExcel(ctx.Request.Context(), "ports")
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "导出端口数据失败")
		return
	}
	response.Download(ctx, response.FileTypeXlsx, name, data)
}

// ExportCables 导出线缆信息。
func (h *Handler) ExportCables(ctx *gin.Context) {
	data, name, err := h.svc.ExportExcel(ctx.Request.Context(), "cables")
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "导出线缆数据失败")
		return
	}
	response.Download(ctx, response.FileTypeXlsx, name, data)
}
