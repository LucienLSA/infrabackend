package softwarerepo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"

	dom "aidoc-backend/internal/domain/software/softwarerepo"
	"aidoc-backend/internal/pkg/response"
	svc "aidoc-backend/internal/service/software/softwarerepo"

	"github.com/gin-gonic/gin"
)

type Handler struct{ s *svc.Service }

func NewHandler(s *svc.Service) *Handler { return &Handler{s: s} }

func (h *Handler) List(ctx *gin.Context) {
	pageStr := ctx.Query("page")
	sizeStr := ctx.Query("page_size")
	hasPage := pageStr != "" || sizeStr != ""
	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(sizeStr)
	if hasPage {
		if page <= 0 {
			page = 1
		}
		if pageSize <= 0 {
			pageSize = 20
		}
	} else {
		page = 1
		pageSize = 0
	}
	args := dom.ListArgs{
		Page:     page,
		PageSize: pageSize,
		Name:     ctx.Query("name"),
		Version:  ctx.Query("version"),
		Arch:     ctx.Query("arch"),
		OS:       ctx.Query("os"),
		SortBy:   ctx.DefaultQuery("sort_by", "created_at"),
		Order:    ctx.DefaultQuery("order", "desc"),
	}
	items, total, err := h.s.List(ctx.Request.Context(), args)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeQueryRes, err.Error(), "获取软件包列表失败")
		return
	}
	data := gin.H{"data": items, "page": page, "page_size": pageSize, "total": total}
	response.Ok(ctx, data)
}

func (h *Handler) Register(ctx *gin.Context) {
	var body struct {
		Name        string `json:"name"`
		Version     string `json:"version"`
		Arch        string `json:"arch"`
		OS          string `json:"os"`
		RepoAbsPath string `json:"repo_abs_path"`
		SizeBytes   uint64 `json:"size_bytes"`
	}
	if err := ctx.ShouldBindJSON(&body); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	res, msg, err := h.s.Register(ctx.Request.Context(), dom.RegisterInput{
		Name:        body.Name,
		Version:     body.Version,
		Arch:        body.Arch,
		OS:          body.OS,
		RepoAbsPath: body.RepoAbsPath,
		SizeBytes:   body.SizeBytes,
	})
	if err != nil {
		if msg == "" {
			msg = "登记入库失败"
		}
		response.ErrWithMsg(ctx, response.ErrorCodeParameterInvalid, err.Error(), msg)
		return
	}
	response.Ok(ctx, res)
}

func (h *Handler) Update(ctx *gin.Context) {
	idStr := ctx.Param("id")
	idU64, _ := strconv.ParseUint(idStr, 10, 64)
	var m map[string]any
	if err := json.NewDecoder(ctx.Request.Body).Decode(&m); err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeParseText, err.Error(), "请求体解析失败")
		return
	}
	updated, err := h.s.Update(ctx.Request.Context(), uint64(idU64), m)
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeUpdateRes, err.Error(), "更新软件包记录失败")
		return
	}
	response.Ok(ctx, updated)
}

func (h *Handler) Delete(ctx *gin.Context) {
	idStr := ctx.Param("id")
	idU64, _ := strconv.ParseUint(idStr, 10, 64)
	delFile := ctx.DefaultQuery("delete_file", "false") == "true"
	m, err := h.s.Delete(ctx.Request.Context(), uint64(idU64))
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeRemoveRes, err.Error(), "删除软件包记录失败")
		return
	}
	fileDeleted := false
	if delFile {
		p := m.RepoAbsPath + string(filepath.Separator) + m.Name
		if e := os.Remove(p); e == nil {
			fileDeleted = true
		} else {
			fileDeleted = false
		}
		if delFile && !fileDeleted {
			response.ErrWithMsg(ctx, response.ErrorCodeParseRes, "", "数据库记录已删除，但文件删除失败："+p)
			return
		}
	}
	response.Ok(ctx, dom.DeleteResult{ID: m.ID, Deleted: true, FileDeleted: fileDeleted})
}
