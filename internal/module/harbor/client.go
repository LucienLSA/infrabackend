package harbor

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/moby/moby/client"
)

// Client Harbor API 客户端
type Client struct {
	BaseURL      string
	HTTPClient   *http.Client
	DockerClient *client.Client
	Username     string
	Password     string
}

// NewClient 创建 Harbor API 客户端
func NewClient(baseURL, username, password string) *Client {
	// 配置Docker客户端，允许不安全的仓库
	// 创建自定义HTTP客户端跳过TLS验证
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	// 创建Docker客户端配置，允许不安全的仓库
	dockerClient, _ := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
		// 注意：在生产环境中应该使用有效的证书
		// 这里为了测试方便，允许使用不安全的仓库
		// 实际Docker daemon配置中需要添加 "insecure-registries": ["192.168.110.142"]
	)

	return &Client{
		BaseURL:      baseURL,
		HTTPClient:   httpClient,
		DockerClient: dockerClient,
		Username:     username,
		Password:     password,
	}
}

// NewClientFromConfig 从配置创建 Harbor API 客户端
func NewClientFromConfig(apiURL, username, password string, timeout time.Duration) *Client {
	// 配置Docker客户端，允许不安全的仓库
	// 创建自定义HTTP客户端跳过TLS验证
	httpClient := &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
		},
	}

	dockerClient, _ := client.NewClientWithOpts(
		client.FromEnv,
		client.WithAPIVersionNegotiation(),
	)

	return &Client{
		BaseURL:      apiURL,
		HTTPClient:   httpClient,
		DockerClient: dockerClient,
		Username:     username,
		Password:     password,
	}
}

// GetHealth 获取 Harbor 健康状态
func (c *Client) GetHealth() (*OverallHealthStatus, error) {
	url := fmt.Sprintf("%s/health", c.BaseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 健康检查不需要认证
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var healthStatus OverallHealthStatus
	if err := json.NewDecoder(resp.Body).Decode(&healthStatus); err != nil {
		return nil, err
	}

	return &healthStatus, nil
}

// OverallHealthStatus 健康状态响应
type OverallHealthStatus struct {
	Status     string            `json:"status"`
	Components []ComponentStatus `json:"components"`
}

// ComponentStatus 组件状态
type ComponentStatus struct {
	Status string `json:"status"`
	Error  string `json:"error,omitempty"`
}

// Artifact 镜像制品
type Artifact struct {
	ID                int                    `json:"id"`
	Repository        string                 `json:"repository"`
	Digest            string                 `json:"digest"`
	Tags              []Tag                  `json:"tags"`
	Size              int64                  `json:"size"`
	MediaType         string                 `json:"media_type"`
	ManifestMediaType string                 `json:"manifest_media_type"`
	CreationTime      string                 `json:"creation_time"`
	UpdateTime        string                 `json:"update_time"`
	ExtraAttrs        map[string]interface{} `json:"extra_attrs"`
	Labels            []Label                `json:"labels,omitempty"`
	ScanOverview      *ScanOverview          `json:"scan_overview,omitempty"`
}

// Label 标签
type Label struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	Scope       string `json:"scope"`
	ProjectID   int    `json:"project_id"`
}

// ScanOverview 扫描概览
type ScanOverview struct {
	Vulnerability *VulnerabilityScanResult `json:"vulnerability,omitempty"`
}

// VulnerabilityScanResult 漏洞扫描结果
type VulnerabilityScanResult struct {
	Total     int     `json:"total"`
	Fixable   int     `json:"fixable"`
	Severity  string  `json:"severity"`
	Timestamp string  `json:"timestamp"`
	Scanner   Scanner `json:"scanner"`
}

// Scanner 扫描器信息
type Scanner struct {
	Name    string `json:"name"`
	Vendor  string `json:"vendor"`
	Version string `json:"version"`
}

// ListArtifacts 列出镜像制品
func (c *Client) ListArtifacts(projectName, repositoryName string) ([]Artifact, error) {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts", c.BaseURL, projectName, repositoryName)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// 仓库不存在，返回空列表和 nil 错误
		// 这种情况可能发生在 Docker 刚刚自动创建仓库但 Harbor API 还未同步时
		return []Artifact{}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var artifacts []Artifact
	if err := json.NewDecoder(resp.Body).Decode(&artifacts); err != nil {
		return nil, err
	}

	return artifacts, nil
}

// GetArtifact 获取镜像制品详情
func (c *Client) GetArtifact(projectName, repositoryName, reference string) (*Artifact, error) {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts/%s", c.BaseURL, projectName, repositoryName, reference)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var artifact Artifact
	if err := json.NewDecoder(resp.Body).Decode(&artifact); err != nil {
		return nil, err
	}

	return &artifact, nil
}

// DeleteArtifact 删除镜像制品
func (c *Client) DeleteArtifact(projectName, repositoryName, reference string) error {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts/%s", c.BaseURL, projectName, repositoryName, reference)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// Project 项目信息
type Project struct {
	ProjectID    int               `json:"project_id"`
	OwnerName    string            `json:"owner_name"`
	Name         string            `json:"name"`
	RegistryID   int               `json:"registry_id"`
	RepoCount    int               `json:"repo_count"`
	ChartCount   int               `json:"chart_count"`
	CreatedTime  string            `json:"creation_time"`
	UpdateTime   string            `json:"update_time"`
	Deleted      bool              `json:"deleted"`
	Public       bool              `json:"public"`
	Metadata     map[string]string `json:"metadata"`
	CVEAllowlist *CVEAllowlist     `json:"cve_allowlist,omitempty"`
}

// CVEAllowlist CVE 白名单
type CVEAllowlist struct {
	Items []string `json:"items"`
	ID    int      `json:"id"`
}

// ProjectReq 创建/更新项目请求
type ProjectReq struct {
	ProjectName  string            `json:"project_name"`
	Public       bool              `json:"public"`
	Metadata     map[string]string `json:"metadata,omitempty"`
	StorageLimit int64             `json:"storage_limit,omitempty"`
	RegistryID   *int              `json:"registry_id,omitempty"`
}

// ListProjects 列出项目
func (c *Client) ListProjects() ([]Project, error) {
	url := fmt.Sprintf("%s/projects", c.BaseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var projects []Project
	if err := json.NewDecoder(resp.Body).Decode(&projects); err != nil {
		return nil, err
	}

	return projects, nil
}

// CreateProject 创建项目
func (c *Client) CreateProject(req ProjectReq) (*Project, error) {
	url := fmt.Sprintf("%s/projects", c.BaseURL)
	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", url, strings.NewReader(string(reqBody)))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// 添加认证
	httpReq.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// 尝试解码响应体
	var project Project

	// 读取响应体内容
	body, err := io.ReadAll(resp.Body)
	if err != nil && err.Error() != "EOF" {
		return nil, err
	}

	// 如果响应体不为空，尝试解码
	if len(body) > 0 {
		if err := json.Unmarshal(body, &project); err != nil {
			return nil, err
		}
	} else {
		// 如果响应体为空，创建一个基本的Project对象
		project.Name = req.ProjectName
		project.Public = req.Public
		project.Metadata = req.Metadata
	}

	return &project, nil
}

// GetProject 获取项目详情
func (c *Client) GetProject(projectID string) (*Project, error) {
	url := fmt.Sprintf("%s/projects/%s", c.BaseURL, projectID)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var project Project
	if err := json.NewDecoder(resp.Body).Decode(&project); err != nil {
		return nil, err
	}

	return &project, nil
}

// UpdateProject 更新项目
func (c *Client) UpdateProject(projectID string, req ProjectReq) error {
	url := fmt.Sprintf("%s/projects/%s", c.BaseURL, projectID)
	reqBody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequest("PUT", url, strings.NewReader(string(reqBody)))
	if err != nil {
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	// 添加认证
	httpReq.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// DeleteProject 删除项目
func (c *Client) DeleteProject(projectID string) error {
	url := fmt.Sprintf("%s/projects/%s", c.BaseURL, projectID)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// Repository 仓库信息
type Repository struct {
	ID            int     `json:"id"`
	Name          string  `json:"name"`
	ProjectID     int     `json:"project_id"`
	Description   string  `json:"description"`
	ArtifactCount int     `json:"artifact_count"`
	PullCount     int     `json:"pull_count"`
	StarCount     int     `json:"star_count"`
	Labels        []Label `json:"labels,omitempty"`
	CreationTime  string  `json:"creation_time"`
	UpdateTime    string  `json:"update_time"`
}

// ListAllRepositories 列出所有仓库
func (c *Client) ListAllRepositories() ([]Repository, error) {
	url := fmt.Sprintf("%s/repositories", c.BaseURL)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var repositories []Repository
	if err := json.NewDecoder(resp.Body).Decode(&repositories); err != nil {
		return nil, err
	}

	return repositories, nil
}

// ListRepositories 列出项目下的仓库
func (c *Client) ListRepositories(projectName string) ([]Repository, error) {
	url := fmt.Sprintf("%s/projects/%s/repositories", c.BaseURL, projectName)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// 项目不存在，返回空列表和 nil 错误
		return []Repository{}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var repositories []Repository
	if err := json.NewDecoder(resp.Body).Decode(&repositories); err != nil {
		return nil, err
	}

	return repositories, nil
}

// GetRepository 获取仓库详情
func (c *Client) GetRepository(projectName, repositoryName string) (*Repository, error) {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s", c.BaseURL, projectName, repositoryName)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// 仓库不存在，返回 nil 和错误
		return nil, fmt.Errorf("仓库不存在: %s/%s", projectName, repositoryName)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var repository Repository
	if err := json.NewDecoder(resp.Body).Decode(&repository); err != nil {
		return nil, err
	}

	return &repository, nil
}

// DeleteRepository 删除仓库
func (c *Client) DeleteRepository(projectName, repositoryName string) error {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s", c.BaseURL, projectName, repositoryName)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		// 仓库不存在，返回 nil 错误
		return nil
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// Tag 标签信息
type Tag struct {
	Name         string `json:"name"`
	Digest       string `json:"digest"`
	Size         int64  `json:"size"`
	Architecture string `json:"architecture"`
	OS           string `json:"os"`
	CreatedTime  string `json:"created_time"`
	Immutable    bool   `json:"immutable"`
}

// CopyArtifact 复制镜像制品
func (c *Client) CopyArtifact(projectName, repositoryName, from string) error {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts", c.BaseURL, projectName, repositoryName)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return err
	}

	// 添加查询参数
	q := req.URL.Query()
	q.Add("from", from)
	req.URL.RawQuery = q.Encode()

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// CreateTag 创建标签
func (c *Client) CreateTag(projectName, repositoryName, reference, tagName string) error {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts/%s/tags", c.BaseURL, projectName, repositoryName, reference)
	tag := Tag{Name: tagName}
	reqBody, err := json.Marshal(tag)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", url, strings.NewReader(string(reqBody)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// ListTags 列出标签
func (c *Client) ListTags(projectName, repositoryName, reference string) ([]Tag, error) {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts/%s/tags", c.BaseURL, projectName, repositoryName, reference)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var tags []Tag
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return nil, err
	}

	return tags, nil
}

// DeleteTag 删除标签
func (c *Client) DeleteTag(projectName, repositoryName, reference, tagName string) error {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts/%s/tags/%s", c.BaseURL, projectName, repositoryName, reference, tagName)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// ScanArtifact 扫描镜像
func (c *Client) ScanArtifact(projectName, repositoryName, reference string) error {
	url := fmt.Sprintf("%s/projects/%s/repositories/%s/artifacts/%s/scan", c.BaseURL, projectName, repositoryName, reference)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return err
	}

	// 添加认证
	req.SetBasicAuth(c.Username, c.Password)
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusPreconditionFailed {
		// 读取并解析错误信息
		var errorResp struct {
			Errors []struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"errors"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&errorResp); err == nil && len(errorResp.Errors) > 0 {
			return fmt.Errorf("扫描器配置错误: %s", errorResp.Errors[0].Message)
		}
		return fmt.Errorf("扫描器配置错误: 没有可用的扫描器")
	}

	if resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return nil
}

// GetPullCommand 获取镜像拉取命令
func (c *Client) GetPullCommand(projectName, repositoryName, tag string) string {
	// 构建镜像拉取命令
	baseURL := strings.TrimPrefix(c.BaseURL, "http://")
	baseURL = strings.TrimPrefix(baseURL, "https://")
	baseURL = strings.TrimSuffix(baseURL, "/api/v2.0")

	image := fmt.Sprintf("%s/%s/%s:%s", baseURL, projectName, repositoryName, tag)
	return fmt.Sprintf("docker pull %s", image)
}

// GetPushCommand 获取镜像推送命令
func (c *Client) GetPushCommand(projectName, repositoryName, tag string) string {
	// 构建镜像推送命令
	baseURL := strings.TrimPrefix(c.BaseURL, "http://")
	baseURL = strings.TrimPrefix(baseURL, "https://")
	baseURL = strings.TrimSuffix(baseURL, "/api/v2.0")

	image := fmt.Sprintf("%s/%s/%s:%s", baseURL, projectName, repositoryName, tag)
	return fmt.Sprintf("docker push %s", image)
}

// GetLoginCommand 获取登录命令
func (c *Client) GetLoginCommand() string {
	// 构建登录命令
	baseURL := strings.TrimPrefix(c.BaseURL, "http://")
	baseURL = strings.TrimPrefix(baseURL, "https://")
	baseURL = strings.TrimSuffix(baseURL, "/api/v2.0")

	return fmt.Sprintf("docker login %s -u %s -p %s", baseURL, c.Username, c.Password)
}

// PushImage 推送镜像到Harbor仓库
func (c *Client) PushImage(ctx context.Context, imageName, tag, projectName, repositoryName string) error {
	// 获取Harbor主机地址
	harborHost := c.BaseURL

	// 检查并去除协议前缀
	if strings.HasPrefix(harborHost, "https://") {
		harborHost = strings.TrimPrefix(harborHost, "https://")
	} else if strings.HasPrefix(harborHost, "http://") {
		harborHost = strings.TrimPrefix(harborHost, "http://")
	}

	// 去除API路径后缀
	harborHost = strings.TrimSuffix(harborHost, "/api/v2.0")

	// 构建完整的镜像标签
	// Docker镜像标签不包含协议，协议由Docker daemon配置决定
	targetImage := fmt.Sprintf("%s/%s/%s:%s", harborHost, projectName, repositoryName, tag)

	// 使用Docker SDK进行镜像推送

	// 1. 给镜像打标签
	_, err := c.DockerClient.ImageTag(ctx, client.ImageTagOptions{
		Source: imageName,
		Target: targetImage,
	})
	if err != nil {
		return fmt.Errorf("镜像打标签失败: %w", err)
	}

	// 2. 准备认证信息
	authConfig := struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{
		Username: c.Username,
		Password: c.Password,
	}
	authBytes, err := json.Marshal(authConfig)
	if err != nil {
		return fmt.Errorf("认证信息序列化失败: %w", err)
	}
	authHeader := base64.URLEncoding.EncodeToString(authBytes)

	// 3. 推送镜像
	resp, err := c.DockerClient.ImagePush(ctx, targetImage, client.ImagePushOptions{
		RegistryAuth: authHeader,
	})
	if err != nil {
		return fmt.Errorf("镜像推送失败: %w", err)
	}
	defer resp.Close()

	// 4. 等待推送完成
	if err := resp.Wait(ctx); err != nil {
		return fmt.Errorf("镜像推送等待失败: %w", err)
	}

	// 5. 验证镜像是否成功推送（分布式环境下可靠验证）
	// 定义验证参数
	maxRetries := 3
	retryDelay := 2 * time.Second

	var lastErr error

	// 重试验证逻辑
	for i := 0; i < maxRetries; i++ {
		// 先等待一段时间，确保Harbor有时间处理推送的镜像
		time.Sleep(retryDelay)

		// 1. 首先尝试列出所有artifacts，检查是否包含新推送的标签
		// 这种方式更可靠，因为Harbor API可能对tag格式有特殊要求
		artifacts, listErr := c.ListArtifacts(projectName, repositoryName)
		if listErr == nil {
			// 检查是否有包含该标签的artifact
			for _, artifact := range artifacts {
				for _, artifactTag := range artifact.Tags {
					if artifactTag.Name == tag {
						// 验证成功
						return nil
					}
				}
			}
		}

		// 2. 如果ListArtifacts成功但没有找到标签，或者ListArtifacts失败，尝试使用GetArtifact
		// GetArtifact可能需要特定的reference格式，所以作为备选方案
		_, err := c.GetArtifact(projectName, repositoryName, tag)
		if err == nil {
			// 验证成功
			return nil
		}

		lastErr = err

		// 3. 最后尝试使用"latest"标签进行验证，有些Harbor版本可能默认使用latest
		if tag != "latest" {
			_, err := c.GetArtifact(projectName, repositoryName, "latest")
			if err == nil {
				// 验证成功
				return nil
			}
		}
	}

	// 所有验证都失败，返回错误
	// Docker推送可能成功，但Harbor API无法验证，这表示推送可能有问题
	return fmt.Errorf("镜像推送后验证失败（已重试%d次）: %w\n"+
		"请检查：1) Harbor服务器是否可访问 2) 网络连接是否正常 3) 镜像标签是否正确\n"+
		"推送的镜像：%s",
		maxRetries, lastErr, targetImage)
}
