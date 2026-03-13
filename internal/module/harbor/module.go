package harbor

import (
	"aidoc-backend/internal/app"

	"github.com/gin-gonic/gin"
)

// Module 定义 Harbor 模块
type Module struct {
	ctx *app.Context
}

// NewModule 创建 Harbor 模块实例
func NewModule(ctx *app.Context) *Module {
	return &Module{ctx: ctx}
}

// Register 注册 Harbor 模块路由
func (m *Module) Register(engine *gin.Engine, api *gin.RouterGroup, ctx *app.Context) {
	harborGroup := api.Group("/harbor")
	{
		// 健康检查
		harborGroup.GET("/health", m.GetHealth)

		// 项目管理
		harborGroup.GET("/projects", m.ListProjects)
		harborGroup.POST("/projects", m.CreateProject)
		harborGroup.GET("/projects/:project_name", m.GetProject)
		harborGroup.PUT("/projects/:project_name", m.UpdateProject)
		harborGroup.DELETE("/projects/:project_name", m.DeleteProject)

		// 仓库管理
		harborGroup.GET("/repositories", m.ListAllRepositories)
		harborGroup.GET("/projects/:project_name/repositories", m.ListRepositories)
		harborGroup.GET("/projects/:project_name/repositories/:repository_name", m.GetRepository)
		harborGroup.DELETE("/projects/:project_name/repositories/:repository_name", m.DeleteRepository)

		// 镜像管理
		harborGroup.GET("/projects/:project_name/repositories/:repository_name/artifacts", m.ListArtifacts)
		harborGroup.POST("/projects/:project_name/repositories/:repository_name/artifacts", m.CopyArtifact)
		harborGroup.GET("/projects/:project_name/repositories/:repository_name/artifacts/:reference", m.GetArtifact)
		harborGroup.DELETE("/projects/:project_name/repositories/:repository_name/artifacts/:reference", m.DeleteArtifact)
		harborGroup.POST("/projects/:project_name/repositories/:repository_name/artifacts/:reference/tags", m.CreateTag)
		harborGroup.GET("/projects/:project_name/repositories/:repository_name/artifacts/:reference/tags", m.ListTags)
		harborGroup.DELETE("/projects/:project_name/repositories/:repository_name/artifacts/:reference/tags/:tag_name", m.DeleteTag)
		harborGroup.POST("/projects/:project_name/repositories/:repository_name/artifacts/:reference/scan", m.ScanArtifact)
		harborGroup.GET("/projects/:project_name/repositories/:repository_name/pull", m.GetPullCommand)
		harborGroup.GET("/projects/:project_name/repositories/:repository_name/push", m.GetPushCommand)
		harborGroup.POST("/projects/:project_name/repositories/:repository_name/push", m.PushImage)
		harborGroup.GET("/login/command", m.GetLoginCommand)
	}
}
