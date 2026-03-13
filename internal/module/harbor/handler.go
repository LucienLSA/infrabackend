package harbor

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// GetHealth 健康检查
// @Summary      检查 Harbor 服务健康状态
// @Description  检查 Harbor 服务的健康状态
// @Tags         Harbor
// @Accept       json
// @Produce      json
// @Success      200  {object}  OverallHealthStatus
// @Failure      500  {object}  map[string]string
// @Router       /harbor/health [get]
func (m *Module) GetHealth(c *gin.Context) {
	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	healthStatus, err := client.GetHealth()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取健康状态失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, healthStatus)
}

// ListProjects 列出所有项目
// @Summary      获取项目列表
// @Description  获取 Harbor 中的所有项目列表
// @Tags         Harbor
// @Accept       json
// @Produce      json
// @Param        page   query     int  false  "页码"
// @Param        page_size  query     int  false  "每页数量"
// @Success      200  {array}   Project
// @Failure      500  {object}  map[string]string
// @Router       /harbor/projects [get]
func (m *Module) ListProjects(c *gin.Context) {
	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	projects, err := client.ListProjects()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("列出项目失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, projects)
}

// CreateProject 创建新项目
// @Summary      创建项目
// @Description  在 Harbor 中创建新项目
// @Tags         Harbor
// @Accept       json
// @Produce      json
// @Param        request  body      ProjectReq  true  "项目信息"
// @Success      201  {object}  Project
// @Failure      400  {object}  map[string]string
// @Failure      500  {object}  map[string]string
// @Router       /harbor/projects [post]
func (m *Module) CreateProject(c *gin.Context) {
	var req ProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("请求参数错误: %v", err),
		})
		return
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	project, err := client.CreateProject(req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建项目失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, project)
}

// GetProject 获取项目详情
func (m *Module) GetProject(c *gin.Context) {
	projectName := c.Param("project_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	project, err := client.GetProject(projectName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取项目详情失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, project)
}

// UpdateProject 更新项目
func (m *Module) UpdateProject(c *gin.Context) {
	projectName := c.Param("project_name")

	var req ProjectReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("请求参数错误: %v", err),
		})
		return
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.UpdateProject(projectName, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("更新项目失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
	})
}

// DeleteProject 删除项目
func (m *Module) DeleteProject(c *gin.Context) {
	projectName := c.Param("project_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.DeleteProject(projectName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("删除项目失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
	})
}

// ListAllRepositories 列出所有仓库
func (m *Module) ListAllRepositories(c *gin.Context) {
	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	repositories, err := client.ListAllRepositories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("列出所有仓库失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, repositories)
}

// ListRepositories 列出项目下的仓库
func (m *Module) ListRepositories(c *gin.Context) {
	projectName := c.Param("project_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	repositories, err := client.ListRepositories(projectName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("列出项目下的仓库失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, repositories)
}

// GetRepository 获取仓库详情
func (m *Module) GetRepository(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	repository, err := client.GetRepository(projectName, repositoryName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取仓库详情失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, repository)
}

// DeleteRepository 删除仓库
func (m *Module) DeleteRepository(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.DeleteRepository(projectName, repositoryName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("删除仓库失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
	})
}

// ListArtifacts 列出镜像
func (m *Module) ListArtifacts(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	artifacts, err := client.ListArtifacts(projectName, repositoryName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("列出镜像失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, artifacts)
}

// GetArtifact 获取镜像详情
func (m *Module) GetArtifact(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	reference := c.Param("reference")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	artifact, err := client.GetArtifact(projectName, repositoryName, reference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("获取镜像详情失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, artifact)
}

// DeleteArtifact 删除镜像
func (m *Module) DeleteArtifact(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	reference := c.Param("reference")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.DeleteArtifact(projectName, repositoryName, reference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("删除镜像失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
	})
}

// CopyArtifact 复制镜像制品
func (m *Module) CopyArtifact(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	from := c.Query("from")

	if from == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "缺少 from 参数",
		})
		return
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.CopyArtifact(projectName, repositoryName, from)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("复制镜像失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
	})
}

// CreateTag 创建标签
func (m *Module) CreateTag(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	reference := c.Param("reference")

	var req struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("请求参数错误: %v", err),
		})
		return
	}

	if req.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "标签名称不能为空",
		})
		return
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.CreateTag(projectName, repositoryName, reference, req.Name)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("创建标签失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
	})
}

// ListTags 列出标签
func (m *Module) ListTags(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	reference := c.Param("reference")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	tags, err := client.ListTags(projectName, repositoryName, reference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("列出标签失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, tags)
}

// DeleteTag 删除标签
func (m *Module) DeleteTag(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	reference := c.Param("reference")
	tagName := c.Param("tag_name")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.DeleteTag(projectName, repositoryName, reference, tagName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("删除标签失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
	})
}

// ScanArtifact 扫描镜像
func (m *Module) ScanArtifact(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	reference := c.Param("reference")

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	err := client.ScanArtifact(projectName, repositoryName, reference)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("扫描镜像失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"status":  "success",
		"message": "扫描任务已启动",
	})
}

// GetPullCommand 获取镜像拉取命令
func (m *Module) GetPullCommand(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	tag := c.Query("tag")

	if tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "标签参数不能为空",
		})
		return
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	command := client.GetPullCommand(projectName, repositoryName, tag)

	c.JSON(http.StatusOK, gin.H{
		"command": command,
	})
}

// GetPushCommand 获取镜像推送命令
func (m *Module) GetPushCommand(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")
	tag := c.Query("tag")

	if tag == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "标签参数不能为空",
		})
		return
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	command := client.GetPushCommand(projectName, repositoryName, tag)

	c.JSON(http.StatusOK, gin.H{
		"command": command,
	})
}

// GetLoginCommand 获取登录命令
func (m *Module) GetLoginCommand(c *gin.Context) {
	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	command := client.GetLoginCommand()

	c.JSON(http.StatusOK, gin.H{
		"command": command,
	})
}

// PushImage 推送镜像到Harbor仓库
func (m *Module) PushImage(c *gin.Context) {
	projectName := c.Param("project_name")
	repositoryName := c.Param("repository_name")

	var req struct {
		ImageName string `json:"image_name"`
		Tag       string `json:"tag"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": fmt.Sprintf("请求参数错误: %v", err),
		})
		return
	}

	if req.ImageName == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "镜像名称不能为空",
		})
		return
	}

	if req.Tag == "" {
		req.Tag = "latest"
	}

	// 从配置中获取 Harbor API 信息
	cfg := m.ctx.Config.Harbor
	client := NewClientFromConfig(cfg.APIURL, cfg.Username, cfg.Password, cfg.Timeout)

	// 推送镜像
	err := client.PushImage(c, req.ImageName, req.Tag, projectName, repositoryName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("推送镜像失败: %v", err),
		})
		return
	}

	// 获取完整的镜像名称
	harborHost := strings.TrimPrefix(cfg.APIURL, "http://")
	harborHost = strings.TrimPrefix(harborHost, "https://")
	harborHost = strings.TrimSuffix(harborHost, "/api/v2.0")
	targetImage := fmt.Sprintf("%s/%s/%s:%s", harborHost, projectName, repositoryName, req.Tag)

	c.JSON(http.StatusOK, gin.H{
		"status":       "success",
		"message":      "镜像推送成功",
		"image":        targetImage,
		"project_name": projectName,
		"repository":   repositoryName,
		"tag":          req.Tag,
	})
}
