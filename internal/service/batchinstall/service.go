package batchinstall

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"aidoc-backend/internal/domain/batchinstall"
	"aidoc-backend/internal/pkg/aggregate"
	tasksrepo "aidoc-backend/internal/repo/tasks"
)

const (
	defaultTemplateDir = "/var/www/html"
	defaultPXEHome     = "/home/pxe"
	defaultTFTPDir     = "/srv/tftp"
)

// Service 负责批量装机业务。
type Service struct {
	mu    sync.RWMutex
	tasks map[string]*batchinstall.BatchInstallResponse
	repo  *tasksrepo.Repository
}

// NewService 创建服务。
func NewService(repo *tasksrepo.Repository) *Service {
	return &Service{tasks: make(map[string]*batchinstall.BatchInstallResponse), repo: repo}
}

// Templates 返回自动安装模板列表。
func (s *Service) Templates(ctx context.Context) (batchinstall.TemplateResponse, error) {
	entries, _ := os.ReadDir(defaultTemplateDir)
	templates := make([]batchinstall.TemplateInfo, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasSuffix(entry.Name(), "-autoinstall") {
			continue
		}
		tType := "legacy"
		if strings.Contains(entry.Name(), "uefi") {
			tType = "uefi"
		}
		templates = append(templates, batchinstall.TemplateInfo{
			Name: entry.Name(),
			Path: filepath.Join(defaultTemplateDir, entry.Name()),
			Type: tType,
		})
	}
	defaults := []batchinstall.TemplateInfo{
		{Name: "uefi-autoinstall", Path: filepath.Join(defaultTemplateDir, "uefi-autoinstall"), Type: "uefi"},
		{Name: "legacy-autoinstall", Path: filepath.Join(defaultTemplateDir, "legacy-autoinstall"), Type: "legacy"},
	}
	return batchinstall.TemplateResponse{
		Templates:        templates,
		DefaultTemplates: defaults,
	}, nil
}

// ServicesStatus 检查 PXE 组件状态。
func (s *Service) ServicesStatus(ctx context.Context) (batchinstall.ServicesStatus, error) {
	status := batchinstall.ServicesStatus{
		DNSMasq: ServiceState("dnsmasq"),
		Apache:  ServiceState("apache2"),
		TFTP: batchinstall.ServiceState{
			Status:  "inactive",
			Enabled: false,
		},
	}
	if _, err := os.Stat(defaultTFTPDir); err == nil {
		status.TFTP.Status = "active"
		status.TFTP.Enabled = true
	}
	return status, nil
}

// StartServices 启动 dnsmasq/apache2。
func (s *Service) StartServices(ctx context.Context) error {
	cmds := [][]string{
		{"systemctl", "start", "dnsmasq"},
		{"systemctl", "enable", "dnsmasq"},
		{"systemctl", "start", "apache2"},
		{"systemctl", "enable", "apache2"},
	}
	for _, args := range cmds {
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("启动服务失败: %w", err)
		}
	}
	return nil
}

// ISOList 返回 ISO 镜像。
func (s *Service) ISOList(ctx context.Context) (batchinstall.ISOList, error) {
	dirs := []string{defaultPXEHome, defaultTemplateDir, defaultTFTPDir}
	var result batchinstall.ISOList
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || (!strings.HasSuffix(strings.ToLower(entry.Name()), ".iso")) {
				continue
			}
			filePath := filepath.Join(dir, entry.Name())
			stat, err := os.Stat(filePath)
			if err != nil {
				continue
			}
			size := stat.Size()
			result.ISOs = append(result.ISOs, batchinstall.ISOItem{
				Name:   entry.Name(),
				Path:   filePath,
				Size:   size,
				SizeMB: float64(size) / (1024 * 1024),
			})
		}
	}
	return result, nil
}

// CreateAutoinstall 创建模板。
func (s *Service) CreateAutoinstall(ctx context.Context, name, templateType string, cfg batchinstall.InstallConfig) (string, error) {
	targetDir := filepath.Join(defaultTemplateDir, fmt.Sprintf("%s-autoinstall", name))
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return "", err
	}

	userData := generateUserData(cfg, templateType)
	if err := os.WriteFile(filepath.Join(targetDir, "user-data"), []byte(userData), 0o644); err != nil {
		return "", err
	}
	metaData := generateMetaData(cfg)
	if err := os.WriteFile(filepath.Join(targetDir, "meta-data"), []byte(metaData), 0o644); err != nil {
		return "", err
	}
	return targetDir, nil
}

// StartBatchInstall 创建任务。
func (s *Service) StartBatchInstall(ctx context.Context, req batchinstall.BatchInstallRequest) batchinstall.BatchInstallResponse {
	taskID := fmt.Sprintf("batch_install_%d", time.Now().Unix())
	now := time.Now().Format(time.RFC3339)
	targets := make([]batchinstall.InstallStatus, 0, len(req.TargetIPs))
	for _, ip := range req.TargetIPs {
		targets = append(targets, batchinstall.InstallStatus{
			IP:        ip,
			Status:    "pending",
			StartTime: now,
			Logs:      []string{},
		})
	}
	resp := batchinstall.BatchInstallResponse{
		TaskID:        taskID,
		Status:        "running",
		TotalTargets:  len(req.TargetIPs),
		Targets:       targets,
		CreatedAt:     now,
		LastUpdatedAt: now,
	}
	s.mu.Lock()
	s.tasks[taskID] = &resp
	s.mu.Unlock()
	_ = s.repo.Create(ctx, &tasksrepo.TaskModel{TaskID: taskID, Type: "batch_install", Status: "running", Payload: "", CreatedAt: time.Now(), StartedAt: time.Now()})

	go s.simulateInstall(taskID)
	return resp
}

// Task 返回单个任务。
func (s *Service) Task(taskID string) (batchinstall.BatchInstallResponse, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[taskID]
	if !ok {
		return batchinstall.BatchInstallResponse{}, false
	}
	return *task, true
}

// Tasks 返回全部任务。
func (s *Service) Tasks() []batchinstall.BatchInstallResponse {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]batchinstall.BatchInstallResponse, 0, len(s.tasks))
	for _, task := range s.tasks {
		list = append(list, *task)
	}
	return list
}

// CancelTask 标记任务取消。
func (s *Service) CancelTask(taskID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	task, ok := s.tasks[taskID]
	if !ok {
		return false
	}
	task.Status = "cancelled"
	task.LastUpdatedAt = time.Now().Format(time.RFC3339)
	return true
}

// Logs 返回某个目标的日志。
func (s *Service) Logs(taskID, ip string) ([]string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	task, ok := s.tasks[taskID]
	if !ok {
		return nil, false
	}
	for _, target := range task.Targets {
		if target.IP == ip {
			return target.Logs, true
		}
	}
	return nil, false
}

func (s *Service) simulateInstall(taskID string) {
	for step := 0; step <= 10; step++ {
		time.Sleep(1 * time.Second)
		s.mu.Lock()
		task, ok := s.tasks[taskID]
		if !ok {
			s.mu.Unlock()
			return
		}
		progress := step * 10
		for i := range task.Targets {
			target := &task.Targets[i]
			if target.Status == "pending" && step == 0 {
				target.Status = "installing"
			}
			if target.Status != "installing" {
				continue
			}
			target.Progress = progress
			target.Message = fmt.Sprintf("安装进度: %d%%", progress)
			target.Logs = append(target.Logs, fmt.Sprintf("[%s] %s", time.Now().Format(time.RFC3339), target.Message))
			if progress == 100 {
				if rand.Intn(10) == 0 {
					target.Status = "failed"
					target.Message = "安装失败: 模拟错误"
					task.Failed++
				} else {
					target.Status = "completed"
					target.Message = "安装完成"
					task.Completed++
				}
				target.EndTime = time.Now().Format(time.RFC3339)
			}
		}
		if task.Completed+task.Failed >= task.TotalTargets {
			task.Status = "completed"
			agg := aggregate.AggregateBatchInstall(*task)
			_ = aggregate.WriteResult(context.Background(), s.repo, task.TaskID, "completed", time.Now(), agg)
		}
		task.LastUpdatedAt = time.Now().Format(time.RFC3339)
		s.mu.Unlock()
	}
}

func generateUserData(cfg batchinstall.InstallConfig, templateType string) string {
	if templateType == "legacy" {
		return legacyUserData(cfg)
	}
	return uefiUserData(cfg)
}

func uefiUserData(cfg batchinstall.InstallConfig) string {
	return fmt.Sprintf(`#cloud-config
timezone: %s
keyboard:
  layout: %s
identity:
  hostname: %s
  username: %s
  password: %s
packages:
  - %s
`, cfg.Timezone, cfg.KeyboardLayout, cfg.Hostname, cfg.Username, cfg.Password, strings.Join(cfg.Packages, " "))
}

func legacyUserData(cfg batchinstall.InstallConfig) string {
	return uefiUserData(cfg)
}

func generateMetaData(cfg batchinstall.InstallConfig) string {
	return fmt.Sprintf("instance-id: %s\nlocal-hostname: %s\n", cfg.Hostname, cfg.Hostname)
}

func ServiceState(name string) batchinstall.ServiceState {
	state := batchinstall.ServiceState{
		Status:  "inactive",
		Enabled: false,
	}
	if err := exec.Command("systemctl", "is-active", name).Run(); err == nil {
		state.Status = "active"
	}
	if err := exec.Command("systemctl", "is-enabled", name).Run(); err == nil {
		state.Enabled = true
	}
	return state
}

// RedfishBoot 执行 Redfish 启动配置和重置操作。
func (s *Service) RedfishBoot(ctx context.Context, req batchinstall.RedfishBootRequest) (batchinstall.RedfishBootResponse, error) {
	var resp batchinstall.RedfishBootResponse
	var logs strings.Builder
	resp.Steps = make([]struct {
		Action  string `json:"action"`
		Success bool   `json:"success"`
		Message string `json:"message"`
	}, 0, 2)

	// 记录日志
	logs.WriteString(fmt.Sprintf("服务器IP: %s\n", req.ServerIP))
	logs.WriteString(fmt.Sprintf("启动项: %s\n", req.BootNext))
	logs.WriteString(fmt.Sprintf("认证信息: 用户名=%s\n", req.AuthUser))
	logs.WriteString(fmt.Sprintf("厂商: %s\n", req.Manufacturer))

	// 构建脚本路径
	var scriptPath string
	switch strings.ToLower(req.Manufacturer) {
	case "asus", "华硕":
		scriptPath = "scripts/pxe/asus_redfish_boot.sh"
	default:
		return resp, fmt.Errorf("不支持的厂商: %s", req.Manufacturer)
	}

	// 验证脚本是否存在
	if _, err := os.Stat(scriptPath); os.IsNotExist(err) {
		return resp, fmt.Errorf("Redfish 启动脚本不存在: %s", scriptPath)
	}

	// 设置默认重置类型
	resetType := req.ResetType
	if resetType == "" {
		resetType = "ForceRestart"
	}

	// 构建命令参数
	cmdArgs := []string{
		scriptPath,
		req.ServerIP,
		req.BootNext,
		req.AuthUser,
		req.AuthPass,
		resetType,
	}

	// 执行 Redfish 启动脚本
	cmd := exec.CommandContext(ctx, cmdArgs[0], cmdArgs[1:]...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return resp, fmt.Errorf("Redfish 启动失败: %v, 输出: %s", err, string(output))
	}

	// 解析输出，提取关键信息
	outputStr := string(output)
	logs.WriteString(outputStr)

	// 设置响应状态
	resp.Status = "success"
	resp.Message = "Redfish 启动配置和重置操作成功"
	resp.Logs = logs.String()
	return resp, nil
}

// PXEDeploy 执行 PXE 部署操作。
func (s *Service) PXEDeploy(ctx context.Context, req batchinstall.PXEDeployRequest) (batchinstall.PXEDeployResponse, error) {
	var resp batchinstall.PXEDeployResponse
	var outputStr strings.Builder

	// 构建脚本路径
	// 根据操作系统版本选择正确的脚本路径
	cwd, _ := os.Getwd()
	var generateScriptPath string

	// 根据 OSVersion 选择脚本路径
	switch req.OSVersion {
	case "ubuntu22.04.05":
		generateScriptPath = filepath.Join(cwd, "scripts/pxe/ubuntu220405/generate_configs.sh")
	case "centos7.9":
		generateScriptPath = filepath.Join(cwd, "scripts/pxe/centos79/generate_configs.sh")
	case "centos8.5":
		generateScriptPath = filepath.Join(cwd, "scripts/pxe/centos85/generate_configs.sh")
	default:
		return resp, fmt.Errorf("不支持的操作系统版本: %s，支持的版本有: ubuntu22.04、centos7.9、centos8.5", req.OSVersion)
	}

	// 输出当前工作目录和脚本路径，用于调试
	outputStr.WriteString(fmt.Sprintf("当前工作目录: %s\n", cwd))
	outputStr.WriteString(fmt.Sprintf("生成配置脚本路径: %s\n", generateScriptPath))

	// 验证脚本是否存在
	if _, err := os.Stat(generateScriptPath); os.IsNotExist(err) {
		return resp, fmt.Errorf("PXE 配置生成脚本不存在: %s", generateScriptPath)
	}

	// 设置默认值
	timezone := req.Timezone
	if timezone == "" {
		timezone = "Asia/Shanghai"
	}

	// 解析网络段
	network := ""
	if parts := strings.Split(req.ServerIP, "."); len(parts) >= 3 {
		network = strings.Join(parts[:3], ".")
	}

	// 执行 generate_configs.sh 生成配置文件并设置服务
	outputStr.WriteString("=== 执行配置文件生成脚本 ===\n")

	// 构建命令参数
	generateCmdArgs := []string{
		generateScriptPath,
		"--ip=" + req.ServerIP,
		"--password=" + req.Password,
		"--tftpboot-dir=" + req.TFTPBootDir,
		"--www-dir=" + req.WWWDIR,
		"--dnsmasq-conf=" + req.DNSMASQConf,
		"--timezone=" + timezone,
		"--source-id=" + req.InstallSource,
		"--drivers-install=" + fmt.Sprintf("%t", req.InstallDrivers),
		"--hostname=" + req.Hostname,
		"--username=" + req.Username,
		"--pxe-interface=" + req.PXEInterface,
		"--ntp-servers=" + req.NtpServerIP,
		"--kernel-package=" + req.KernelPackage,
		"--network=" + network,
	}

	// 执行配置文件生成脚本
	generateCmd := exec.CommandContext(ctx, generateCmdArgs[0], generateCmdArgs[1:]...)
	generateOutput, err := generateCmd.CombinedOutput()
	if err != nil {
		outputStr.WriteString(string(generateOutput))
		outputStr.WriteString(fmt.Sprintf("\n生成配置文件失败: %v\n", err))
		resp.Logs = outputStr.String()
		resp.Status = "failed"
		resp.Message = "生成配置文件失败"
		return resp, fmt.Errorf("生成配置文件失败: %v, 输出: %s", err, string(generateOutput))
	}

	outputStr.WriteString(string(generateOutput))
	outputStr.WriteString("\n=== 配置文件生成完成 ===\n")

	// 构建响应
	resp.Status = "success"
	resp.Message = "PXE 部署成功完成"
	resp.Logs = outputStr.String()
	resp.Summary.ServerIP = req.ServerIP
	resp.Summary.PXERange = fmt.Sprintf("%s.100 - %s.200", network, network)
	return resp, nil
}
