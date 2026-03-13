package topology

import (
	"aidoc-backend/internal/pkg/response"
	topologysvc "aidoc-backend/internal/service/topology"

	"github.com/gin-gonic/gin"
)

// TopologyHandler 负责拓扑检查接口。
type TopologyHandler struct {
	svc *topologysvc.Service
}

// NewTopologyHandler 创建拓扑检查处理器。
func NewTopologyHandler(svc *topologysvc.Service) *TopologyHandler {
	return &TopologyHandler{svc: svc}
}

// Check 执行拓扑检查。
func (h *TopologyHandler) Check(ctx *gin.Context) {
	result, err := h.svc.Check(ctx.Request.Context())
	if err != nil {
		response.ErrWithMsg(ctx, response.ErrorCodeInternalServer, err.Error(), "拓扑检查失败")
		return
	}
	response.Ok(ctx, result)
}
