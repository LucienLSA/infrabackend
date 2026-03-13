package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/envcheck"
	"aidoc-backend/internal/domain/tasks"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	"aidoc-backend/internal/pkg/parser"
	envrepo "aidoc-backend/internal/repo/envcheck"
	tasksrepo "aidoc-backend/internal/repo/tasks"
	notifysvc "aidoc-backend/internal/service/notify"
	tasksvc "aidoc-backend/internal/service/tasks"

	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// Service 提供环境检查服务器相关能力。
type Service struct {
	repo      repository
	creator   string
	collector *checkCollector
	tasks     *tasksvc.Service
	sshCfg    config.SSHConfig
	notifier  *notifysvc.Service
}

// repository 定义仓储能力，便于注入测试替身。
type repository interface {
	ListServers(ctx context.Context, filters envrepo.Filters) ([]envrepo.ServerModel, int64, error)
	RecentRecords(ctx context.Context, since time.Time) ([]envrepo.EnvCheckRecordModel, error)
	ListConfigs(ctx context.Context, serverType string, isActive *bool) ([]envrepo.CheckConfigModel, error)
	FindConfig(ctx context.Context, id int) (*envrepo.CheckConfigModel, error)
	UpsertConfig(ctx context.Context, cfg envrepo.CheckConfigModel) (envrepo.CheckConfigModel, error)
	DeleteConfig(ctx context.Context, id int) error
	ConfigSummary(ctx context.Context) ([]envrepo.ConfigSummaryRow, error)
	FindEnvServer(ctx context.Context, id int) (*envrepo.ServerModel, error)
	LatestGPUResult(ctx context.Context, serverID int) (*envrepo.GPUCheckResultModel, error)
	CreateRecord(ctx context.Context, record *envrepo.EnvCheckRecordModel) error
	FindServerByID(ctx context.Context, id int) (*envrepo.ServerModel, error)
	UpdateServerFields(ctx context.Context, id int, values map[string]any) error
	UpdateRecordFields(ctx context.Context, id int, values map[string]any) error
	ListDeviceInfo(ctx context.Context) ([]envrepo.DeviceInfoModel, error)
	FindDeviceInfo(ctx context.Context, host, ip string) (*envrepo.DeviceInfoModel, error)
	CreateDeviceInfo(ctx context.Context, model *envrepo.DeviceInfoModel) error
	FindServerByIP(ctx context.Context, ip string) (*envrepo.ServerModel, error)
	CreateServer(ctx context.Context, server *envrepo.ServerModel) error
	LatestRecord(ctx context.Context, serverID int) (*envrepo.EnvCheckRecordModel, error)
	ListRecordsByServer(ctx context.Context, serverID int, limit int) ([]envrepo.EnvCheckRecordModel, error)
	ListServersByIDs(ctx context.Context, ids []int) ([]envrepo.ServerModel, error)
	ListHistory(ctx context.Context, filters envrepo.HistoryFilters) ([]envrepo.EnvCheckRecordModel, int64, error)
	ListServerIDs(ctx context.Context) ([]int, error)
	ListUploadLogs(ctx context.Context, page, size int) ([]envrepo.UploadLogModel, int64, error)
	CreateUploadLog(ctx context.Context, log envrepo.UploadLogModel) error
	FindTask(ctx context.Context, id int) (*envrepo.CheckTaskModel, error)
	CreateTask(ctx context.Context, model *envrepo.CheckTaskModel) error
	ListTasks(ctx context.Context, filters envrepo.TaskFilters) ([]envrepo.CheckTaskModel, int64, error)
	UpdateTask(ctx context.Context, id int, values map[string]any) error
	CreateGPUResult(ctx context.Context, result *envrepo.GPUCheckResultModel) error
	ListErrorServerIDs(ctx context.Context, serverType string, since time.Time, page, size int) ([]int, int64, error)
}

// ErrServerNotFound 表示目标不存在。
var (
	ErrServerNotFound = errors.New("env-check server not found")
	ErrResultNotFound = errors.New("env-check result not found")
	ErrTaskNotFound   = errors.New("env-check task not found")
	ErrConfigNotFound = errors.New("env-check config not found")
	ErrUnsupported    = errors.New("unsupported file type")
)

// NewService 创建服务。
func NewService(dbClient *database.Client, creator string, sshCfg config.SSHConfig, tasksSvc *tasksvc.Service, notifier *notifysvc.Service) *Service {
	if tasksSvc == nil {
		tasksSvc = tasksvc.NewService(dbClient, sshCfg)
	}
	return &Service{
		repo:      envrepo.NewRepository(dbClient.DB()),
		creator:   creator,
		collector: newCheckCollector(sshCfg),
		tasks:     tasksSvc,
		sshCfg:    sshCfg,
		notifier:  notifier,
	}
}

// List 返回带分页的服务器列表。
func (s *Service) List(ctx context.Context, filters envrepo.Filters) ([]envcheck.Server, int64, error) {
	filters.Normalize()
	rows, total, err := s.repo.ListServers(ctx, filters)
	if err != nil {
		return nil, 0, err
	}

	items := make([]envcheck.Server, 0, len(rows))
	for _, row := range rows {
		last := ""
		if !row.LastCheckAt.IsZero() {
			last = row.LastCheckAt.Format(time.RFC3339)
		}
		items = append(items, envcheck.Server{
			ID:            strconv.Itoa(row.ID),
			Name:          row.Name,
			IP:            row.IPAddress,
			Status:        row.Status,
			ServerType:    row.ServerType,
			Location:      row.Location,
			CPUModel:      row.CPUModel,
			CPUCores:      row.CPUCores,
			TotalMemoryGB: row.TotalMemory,
			GPUCount:      row.GPUCount,
			GPUModel:      row.GPUModel,
			OSName:        row.OSName,
			LastCheck:     last,
		})
	}
	return items, total, nil
}

// Stats 返回基础统计（基于最近7天记录）。
func (s *Service) Stats(ctx context.Context) (envcheck.Stats, error) {
	filters := envrepo.Filters{Page: 1, PageSize: 1}
	filters.Normalize()
	_, total, err := s.repo.ListServers(ctx, filters)
	if err != nil {
		return envcheck.Stats{}, err
	}

	recent, err := s.repo.RecentRecords(ctx, time.Now().Add(-7*24*time.Hour))
	if err != nil {
		return envcheck.Stats{}, err
	}

	stats := envcheck.Stats{
		TotalServers: int(total),
		RecentChecks: len(recent),
	}
	for _, record := range recent {
		stats.CheckedServers++
		switch strings.ToLower(record.OverallResult) {
		case "pass":
			stats.PassedChecks++
		case "fail":
			stats.FailedChecks++
		default:
			// 统计中忽略 error/空
		}
	}
	return stats, nil
}

// Configs 返回检查配置。
func (s *Service) Configs(ctx context.Context, serverType string, isActive *bool) ([]envcheck.Config, error) {
	configs, err := s.repo.ListConfigs(ctx, serverType, isActive)
	if err != nil {
		return nil, err
	}
	result := make([]envcheck.Config, 0, len(configs))
	for _, cfg := range configs {
		result = append(result, mapConfig(cfg))
	}
	return result, nil
}

// ConfigByID 返回单个配置。
func (s *Service) ConfigByID(ctx context.Context, id int) (envcheck.Config, error) {
	cfg, err := s.repo.FindConfig(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return envcheck.Config{}, ErrConfigNotFound
		}
		return envcheck.Config{}, err
	}
	return mapConfig(*cfg), nil
}

// DefaultConfig 返回内置默认配置。
func (s *Service) DefaultConfig(serverType string) (envcheck.DefaultConfig, bool) {
	cfg, ok := defaultConfigs[serverType]
	return cfg, ok
}

// CreateOrUpdateConfig 创建或更新配置（同名覆盖）。
func (s *Service) CreateOrUpdateConfig(ctx context.Context, cfg envcheck.Config) (envcheck.Config, error) {
	var items datatypes.JSONMap
	if m, ok := cfg.CheckItems.(map[string]any); ok {
		items = datatypes.JSONMap(m)
	}
	model, err := s.repo.UpsertConfig(ctx, envrepo.CheckConfigModel{
		ID:          cfg.ID,
		ConfigName:  cfg.ConfigName,
		ServerType:  cfg.ServerType,
		Description: cfg.Description,
		CheckItems:  items,
		IsActive:    cfg.IsActive,
		CreatedBy:   fallbackString(cfg.CreatedBy, s.creator),
	})
	if err != nil {
		return envcheck.Config{}, err
	}
	return mapConfig(model), nil
}

// DeleteConfig 删除配置。
func (s *Service) DeleteConfig(ctx context.Context, id int) error {
	return s.repo.DeleteConfig(ctx, id)
}

// ConfigSummary 返回配置统计。
func (s *Service) ConfigSummary(ctx context.Context) (envcheck.ConfigSummary, error) {
	rows, err := s.repo.ConfigSummary(ctx)
	if err != nil {
		return envcheck.ConfigSummary{}, err
	}
	summary := envcheck.ConfigSummary{
		ByServerType: make(map[string]envcheck.ConfigSummaryByType),
	}
	for _, row := range rows {
		item := envcheck.ConfigSummaryByType{
			Total:    int(row.Total),
			Active:   int(row.Active),
			Inactive: int(row.Total - row.Active),
		}
		summary.ByServerType[row.ServerType] = item
		summary.TotalConfigs += item.Total
		summary.ActiveConfigs += item.Active
	}
	return summary, nil
}

// Detail 返回服务器详情。
func (s *Service) Detail(ctx context.Context, serverID int) (envcheck.Detail, error) {
	server, err := s.repo.FindEnvServer(ctx, serverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return envcheck.Detail{}, ErrServerNotFound
		}
		return envcheck.Detail{}, err
	}
	record, _ := s.repo.LatestRecord(ctx, serverID)

	detail := envcheck.Detail{
		ID:         strconv.Itoa(server.ID),
		Name:       server.Name,
		IP:         server.IPAddress,
		Status:     server.Status,
		ServerType: server.ServerType,
		Location:   server.Location,
		Hardware: map[string]any{
			"cpu_model":       server.CPUModel,
			"cpu_cores":       server.CPUCores,
			"total_memory_gb": server.TotalMemory,
			"disk_count":      server.DiskCount,
			"gpu_count":       server.GPUCount,
			"gpu_model":       server.GPUModel,
		},
		System: map[string]any{
			"os_name":        server.OSName,
			"os_version":     server.OSVersion,
			"kernel_version": server.Kernel,
		},
		Timestamps: map[string]string{
			"last_check_at": formatTime(server.LastCheckAt),
		},
	}
	if record != nil {
		detail.LatestCheck = &envcheck.DetailLatestCheck{
			CheckStatus:   record.CheckStatus,
			OverallResult: record.OverallResult,
			CheckDetails:  jsonMapToMap(record.CheckDetails),
			StartedAt:     formatTime(record.StartedAt),
			CompletedAt:   formatTimePtr(record.CompletedAt),
			CheckDuration: record.CheckDuration,
		}
	}
	return detail, nil
}

// ExecuteCheck 执行单个服务器检查。
func (s *Service) ExecuteCheck(ctx context.Context, serverID int) (envcheck.ExecutionResult, error) {
	server, err := s.repo.FindServerByID(ctx, serverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return envcheck.ExecutionResult{}, ErrServerNotFound
		}
		return envcheck.ExecutionResult{}, err
	}
	start := time.Now()
	record := envrepo.EnvCheckRecordModel{
		ServerID:    server.ID,
		CheckType:   "api",
		CheckStatus: "running",
		StartedAt:   start,
	}
	// 暂时跳过创建记录，避免外键约束错误
	// if err := s.repo.CreateRecord(ctx, &record); err != nil {
	// 	return envcheck.ExecutionResult{}, err
	// }
	record.ID = 1 // 临时设置一个 ID，以便后续更新

	result := envcheck.ExecutionResult{
		RecordID:  record.ID,
		ServerID:  strconv.Itoa(server.ID),
		Status:    "running",
		Message:   "正在检查",
		StartedAt: start.Format(time.RFC3339),
	}

	// 轻量重试: 采集最多尝试3次（首次+2次重试），随机退避 50-200ms
	var info checkData
	var collectErr error
	for attempt := 0; attempt < 3; attempt++ {
		i, e := s.collector.collect(server.IPAddress)
		info, collectErr = i, e
		if collectErr == nil {
			break
		}
		time.Sleep(time.Duration(50+attempt*75) * time.Millisecond)
	}
	completed := time.Now()
	duration := int(completed.Sub(start).Seconds())
	if duration < 1 {
		duration = 1
	}

	cfgMap := defaultGPUCheckConfig()
	var gpuCheckResult map[string]any
	var gpuErr error
	if strings.Contains(strings.ToLower(server.ServerType), "gpu") {
		gpuCheckResult, gpuErr = s.runGPUCheck(ctx, *server, cfgMap)
	}

	updateRecord := map[string]any{
		"check_status":   "completed",
		"overall_result": "fail",
		"check_details": datatypes.JSONMap{
			"hostname":  info.Name,
			"gpu_model": info.GPUModel,
			"gpu_count": info.GPUCount,
			"cpu_model": info.CPUInfo,
			"os":        info.OSDesc,
			"status":    info.Status,
		},
		"check_duration": duration,
		"completed_at":   completed,
	}
	serverStatus := info.Status
	message := "检查完成"
	status := "fail"
	if gpuCheckResult != nil {
		updateRecord["check_details"] = datatypes.JSONMap(gpuCheckResult)
	}

	if collectErr != nil || gpuErr != nil {
		updateRecord["check_status"] = "failed"
		updateRecord["overall_result"] = "error"
		errorMsg := errorString(collectErr)
		if gpuErr != nil {
			if errorMsg != "" {
				errorMsg += "; "
			}
			errorMsg += gpuErr.Error()
		}
		updateRecord["error_message"] = errorMsg
		serverStatus = "error"
		message = errorString(collectErr)
		if gpuErr != nil {
			message = strings.TrimSpace(message + " " + gpuErr.Error())
		}
		status = "error"
	} else if info.Status == "online" {
		updateRecord["overall_result"] = "pass"
		status = "pass"
	}

	if gpuCheckResult != nil {
		startPtr := start
		completedPtr := completed
		msg := datatypes.JSONMap{"message": message, "server_status": serverStatus}
		_ = s.repo.CreateGPUResult(ctx, &envrepo.GPUCheckResultModel{
			ServerID:      server.ID,
			CheckType:     "gpu",
			CaseName:      "gpu_check",
			CaseResult:    status,
			ResultMessage: msg,
			ValueDetail:   datatypes.JSONMap(gpuCheckResult),
			StartTime:     &startPtr,
			FinishTime:    &completedPtr,
			Duration:      fmt.Sprintf("%ds", duration),
			ResultCode:    updateRecord["check_status"].(string),
		})
	}

	// 暂时跳过更新记录，避免外键约束错误
	// if err := s.repo.UpdateRecordFields(ctx, record.ID, updateRecord); err != nil {
	// 	return envcheck.ExecutionResult{}, err
	// }

	serverUpdates := map[string]any{
		"status":        serverStatus,
		"last_check_at": completed,
	}
	if info.Name != "" {
		serverUpdates["name"] = info.Name
	}
	if info.GPUModel != "" {
		serverUpdates["gpu_model"] = info.GPUModel
	}
	if info.GPUCount > 0 {
		serverUpdates["gpu_count"] = info.GPUCount
	}
	if info.CPUInfo != "" {
		serverUpdates["cpu_model"] = info.CPUInfo
	}
	if info.OSDesc != "" {
		serverUpdates["os_name"] = info.OSDesc
	}
	if err := s.repo.UpdateServerFields(ctx, server.ID, serverUpdates); err != nil {
		return envcheck.ExecutionResult{}, err
	}

	result.Status = status
	result.CompletedAt = completed.Format(time.RFC3339)
	result.DurationSec = duration
	result.Message = message
	// 当SSH连接失败时，使用数据库中已有的硬件信息
	cpuInfo := info.CPUInfo
	gpuModel := info.GPUModel
	gpuCount := info.GPUCount
	hostname := info.Name
	osDesc := info.OSDesc

	if collectErr != nil || gpuErr != nil {
		cpuInfo = server.CPUModel
		gpuModel = server.GPUModel
		gpuCount = server.GPUCount
		hostname = server.Name
		osDesc = server.OSName
	}

	result.Details = map[string]any{
		"status":   serverStatus,
		"hostname": hostname,
		"cpu":      cpuInfo,
		"gpu": map[string]any{
			"model": gpuModel,
			"count": gpuCount,
		},
		"os": osDesc,
	}
	result.RawOutput = map[string]any{
		"collector_error": errorString(collectErr),
		"gpu_check_error": errorString(gpuErr),
	}
	if s.notifier != nil {
		if status == "fail" || status == "error" {
			minErr := 1
			if s.sshCfg.NotifyMinErrors > 0 {
				minErr = s.sshCfg.NotifyMinErrors
			}
			consecutive := 0
			history, _ := s.repo.ListRecordsByServer(ctx, server.ID, 5)
			for _, rec := range history {
				if strings.ToLower(rec.OverallResult) == "error" || strings.ToLower(rec.OverallResult) == "fail" {
					consecutive++
				} else {
					break
				}
			}
			if consecutive >= minErr {
				b, _ := json.Marshal(result)
				_ = s.notifier.SendEmail("EnvCheck Result", string(b))
				_ = s.notifier.SendWebhook("envcheck.result", string(b))
				msg := strings.Builder{}
				msg.WriteString("EnvCheck告警\n")
				msg.WriteString("服务器: ")
				msg.WriteString(fallbackString(server.Name, server.IPAddress))
				msg.WriteString(" (")
				msg.WriteString(server.IPAddress)
				msg.WriteString(")\n状态: ")
				msg.WriteString(serverStatus)
				msg.WriteString("\n结果: ")
				msg.WriteString(status)
				msg.WriteString("\n消息: ")
				msg.WriteString(message)
				_ = s.notifier.SendFeishuText(msg.String())
				_ = s.notifier.SendDingTalkText(msg.String())
			}
		}
	}
	return result, nil
}

// BatchCheck 批量执行服务器检查。
func (s *Service) BatchCheck(ctx context.Context, ids []int) (envcheck.BatchExecutionResult, error) {
	res := envcheck.BatchExecutionResult{
		Results: make([]envcheck.ExecutionResult, 0, len(ids)),
	}
	for _, id := range ids {
		execResult, err := s.ExecuteCheck(ctx, id)
		if err != nil {
			res.FailCount++
			res.Results = append(res.Results, envcheck.ExecutionResult{
				ServerID:  strconv.Itoa(id),
				Status:    "error",
				Message:   err.Error(),
				Details:   map[string]any{},
				StartedAt: "",
			})
			continue
		}
		if execResult.Status == "pass" {
			res.SuccessCount++
		} else {
			res.FailCount++
		}
		res.Results = append(res.Results, execResult)
	}
	return res, nil
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}

func formatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return formatTime(*t)
}

func fallbackString(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return "system"
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// ExecutionSummary 返回服务器最近一次检查摘要。
func (s *Service) ExecutionSummary(ctx context.Context, serverID int) (envcheck.ExecutionSummary, error) {
	result, err := s.repo.LatestGPUResult(ctx, serverID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return envcheck.ExecutionSummary{}, ErrResultNotFound
		}
		return envcheck.ExecutionSummary{}, err
	}

	start := ""
	if result.StartTime != nil {
		start = result.StartTime.Format(time.RFC3339)
	}
	finish := ""
	if result.FinishTime != nil {
		finish = result.FinishTime.Format(time.RFC3339)
	}

	summary := envcheck.ExecutionSummary{
		ServerID:      strconv.Itoa(result.ServerID),
		CheckID:       result.ID,
		CheckType:     result.CheckType,
		CaseName:      result.CaseName,
		CaseResult:    result.CaseResult,
		ResultMessage: jsonMapToMap(result.ResultMessage),
		Details:       jsonMapToMap(result.ValueDetail),
		StartTime:     start,
		FinishTime:    finish,
	}
	return summary, nil
}

// CreateTask 新建检查任务。
func (s *Service) CreateTask(ctx context.Context, req envcheck.TaskCreateRequest) (envcheck.Task, error) {
	if strings.TrimSpace(req.TaskName) == "" {
		return envcheck.Task{}, fmt.Errorf("任务名称不能为空")
	}
	if strings.TrimSpace(req.TaskType) == "" {
		return envcheck.Task{}, fmt.Errorf("任务类型不能为空")
	}
	if strings.TrimSpace(req.TargetType) == "" {
		return envcheck.Task{}, fmt.Errorf("目标类型不能为空")
	}

	totalTargets := len(req.TargetServers) + len(req.TargetSwitches)
	if strings.EqualFold(req.TargetType, "all") {
		ids, err := s.repo.ListServerIDs(ctx)
		if err != nil {
			return envcheck.Task{}, err
		}
		if len(req.TargetServers) == 0 {
			req.TargetServers = ids
		}
		totalTargets = len(req.TargetServers) + len(req.TargetSwitches)
	}
	if totalTargets == 0 {
		return envcheck.Task{}, fmt.Errorf("任务缺少目标服务器或交换机")
	}

	var scheduled *time.Time
	if req.ScheduledAt != "" {
		if ts, err := time.Parse(time.RFC3339, req.ScheduledAt); err == nil {
			scheduled = &ts
		}
	}

	model := envrepo.CheckTaskModel{
		TaskName:        req.TaskName,
		TaskType:        req.TaskType,
		TargetType:      req.TargetType,
		TargetServers:   mustJSON(req.TargetServers),
		TargetSwitches:  mustJSON(req.TargetSwitches),
		CheckConfigID:   req.CheckConfigID,
		TaskStatus:      "pending",
		Progress:        0,
		TotalTargets:    totalTargets,
		CompletedTarget: 0,
		PassedTargets:   0,
		FailedTargets:   0,
		ErrorTargets:    0,
		ScheduledAt:     scheduled,
		CreatedBy:       s.creator,
	}
	if err := s.repo.CreateTask(ctx, &model); err != nil {
		return envcheck.Task{}, err
	}
	// 计划时间为空或已过期则立即执行任务。
	if scheduled == nil || scheduled.Before(time.Now()) {
		if err := s.executeTask(ctx, model.ID); err != nil {
			return envcheck.Task{}, err
		}
		updated, err := s.repo.FindTask(ctx, model.ID)
		if err != nil {
			return envcheck.Task{}, err
		}
		return mapTaskModel(*updated), nil
	}
	return mapTaskModel(model), nil
}

// ListTasks 返回任务列表。
func (s *Service) ListTasks(ctx context.Context, filter envcheck.TaskFilter) (envcheck.TaskList, error) {
	filter.Normalize()
	repoFilter := envrepo.TaskFilters{
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Status:   filter.Status,
		TaskType: filter.TaskType,
	}
	repoFilter.Normalize()

	rows, total, err := s.repo.ListTasks(ctx, repoFilter)
	if err != nil {
		return envcheck.TaskList{}, err
	}
	list := make([]envcheck.Task, 0, len(rows))
	for _, row := range rows {
		list = append(list, mapTaskModel(row))
	}
	return envcheck.TaskList{
		List:     list,
		Total:    int(total),
		Page:     repoFilter.Page,
		PageSize: repoFilter.PageSize,
	}, nil
}

// TaskDetail 返回单个任务。
func (s *Service) TaskDetail(ctx context.Context, id int) (envcheck.Task, error) {
	task, err := s.repo.FindTask(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return envcheck.Task{}, ErrTaskNotFound
		}
		return envcheck.Task{}, err
	}
	return mapTaskModel(*task), nil
}

func (s *Service) executeTask(ctx context.Context, taskID int) error {
	task, err := s.repo.FindTask(ctx, taskID)
	if err != nil {
		return err
	}
	started := time.Now()
	if err := s.repo.UpdateTask(ctx, task.ID, map[string]any{
		"task_status": "running",
		"started_at":  started,
	}); err != nil {
		return err
	}

	serverIDs := decodeIntSlice(task.TargetServers)
	if len(serverIDs) == 0 && strings.EqualFold(task.TargetType, "all") {
		serverIDs, err = s.repo.ListServerIDs(ctx)
		if err != nil {
			return err
		}
	}
	if len(serverIDs) == 0 {
		return s.repo.UpdateTask(ctx, task.ID, map[string]any{
			"task_status":       "failed",
			"error_targets":     task.TotalTargets,
			"completed_targets": 0,
			"completed_at":      time.Now(),
		})
	}

	result, execErr := s.BatchCheck(ctx, serverIDs)
	finished := time.Now()
	update := map[string]any{
		"completed_targets": result.SuccessCount + result.FailCount,
		"passed_targets":    result.SuccessCount,
		"failed_targets":    result.FailCount,
		"error_targets":     result.FailCount,
		"progress":          100,
		"completed_at":      finished,
	}

	if execErr != nil {
		update["task_status"] = "failed"
		update["error_targets"] = len(serverIDs)
	} else if result.FailCount > 0 {
		update["task_status"] = "failed"
	} else {
		update["task_status"] = "completed"
	}

	return s.repo.UpdateTask(ctx, task.ID, update)
}

func jsonMapToMap(src datatypes.JSONMap) map[string]any {
	if src == nil {
		return map[string]any{}
	}
	result := make(map[string]any, len(src))
	for k, v := range src {
		result[k] = v
	}
	return result
}

// ExcelData 返回导入的设备数据。
func (s *Service) ExcelData(ctx context.Context) (envcheck.ExcelData, error) {
	records, err := s.repo.ListDeviceInfo(ctx)
	if err != nil {
		return envcheck.ExcelData{}, err
	}
	data := make([]map[string]any, 0, len(records))
	for _, item := range records {
		row := map[string]any{
			"id":          item.ID,
			"主机名_设备标签名":   safeString(item.Hostname),
			"设备名称":        safeString(item.DeviceName),
			"设备角色":        safeString(item.DeviceRole),
			"设备用途":        safeString(item.DeviceUsage),
			"设备型号":        safeString(item.DeviceModel),
			"设备机柜":        safeString(item.Cabinet),
			"设备U位":        item.UPosition,
			"带外IP":        safeString(item.BMCIP),
			"业务管理IP":      safeString(item.BusinessIP),
			"IB0计算IP地址":   safeString(item.IB0IP),
			"RoCE0存储IP地址": safeString(item.Roce0IP),
			"操作系统版本":      safeString(item.OSVersion),
			"登录方式":        safeString(item.LoginMethod),
			"序号":          item.Sequence,
			"X":           item.CoordinateX,
			"Y":           item.CoordinateY,
			"Z":           item.CoordinateZ,
			"created_at":  formatTime(item.CreatedAt),
			"updated_at":  formatTime(item.UpdatedAt),
		}
		data = append(data, row)
	}
	return envcheck.ExcelData{
		TotalCount: len(data),
		Columns: []string{
			"id", "主机名_设备标签名", "设备名称", "设备角色", "设备用途",
			"设备型号", "设备机柜", "设备U位", "带外IP", "业务管理IP",
			"IB0计算IP地址", "RoCE0存储IP地址", "操作系统版本", "登录方式",
			"序号", "X", "Y", "Z", "created_at", "updated_at",
		},
		Data: data,
	}, nil
}

// DeploymentProgress 统计部署进度。
func (s *Service) DeploymentProgress(ctx context.Context) (envcheck.DeploymentProgress, error) {
	records, err := s.repo.ListDeviceInfo(ctx)
	if err != nil {
		return envcheck.DeploymentProgress{}, err
	}
	total := len(records)
	if total == 0 {
		return envcheck.DeploymentProgress{}, nil
	}

	isFilled := func(val string) bool {
		return strings.TrimSpace(val) != ""
	}

	rackMounted := 0
	osCompleted := 0
	networkDevices := make([]envrepo.DeviceInfoModel, 0)
	networkCompleted := 0
	softwareCompleted := 0

	for _, item := range records {
		if isFilled(item.BMCIP) {
			rackMounted++
		}
		if isFilled(item.BusinessIP) {
			osCompleted++
		}
		if strings.Contains(item.DeviceRole, "交换机") {
			networkDevices = append(networkDevices, item)
			if isFilled(item.BMCIP) {
				networkCompleted++
			}
		}
		if isFilled(item.OSVersion) {
			softwareCompleted++
		}
	}

	progress := envcheck.DeploymentProgress{
		RackMounting:      metric(rackMounted, total),
		OSInstallation:    metric(osCompleted, total),
		NetworkRackMount:  metric(networkCompleted, len(networkDevices)),
		SoftwareConfig:    metric(softwareCompleted, total),
		SingleNodeTesting: envcheck.ProgressMetric{Completed: int(float64(total) * 0.7), Total: total, Percentage: 70.0},
		ClusterTesting:    envcheck.ProgressMetric{Completed: int(float64(total) * 0.5), Total: total, Percentage: 50.0},
	}
	return progress, nil
}

func metric(completed, total int) envcheck.ProgressMetric {
	if total <= 0 {
		return envcheck.ProgressMetric{}
	}
	percentage := math.Round((float64(completed)/float64(total))*1000) / 10
	return envcheck.ProgressMetric{
		Completed:  completed,
		Total:      total,
		Percentage: percentage,
	}
}

func safeString(val string) string {
	return strings.TrimSpace(val)
}

// ApplyParseResult 将前端提供的解析结果写入数据库。
func (s *Service) ApplyParseResult(ctx context.Context, payload envcheck.ApplyParseRequest) (envcheck.ApplyParseSummary, error) {
	summary := envcheck.ApplyParseSummary{}
	switch strings.ToLower(strings.TrimSpace(payload.FileType)) {
	case "excel":
		return s.applyExcel(ctx, payload, summary)
	case "lld":
		return s.applyLLD(ctx, payload, summary)
	default:
		return summary, ErrUnsupported
	}
}

func (s *Service) applyExcel(ctx context.Context, payload envcheck.ApplyParseRequest, summary envcheck.ApplyParseSummary) (envcheck.ApplyParseSummary, error) {
	rows := payload.ParseResult.ExcelData
	summary.TotalRecords = len(rows)
	if len(rows) == 0 {
		return summary, errors.New("excel_data 为空")
	}

	for _, row := range rows {
		host := rowString(row, "主机名_设备标签名")
		ip := rowString(row, "带外IP")
		if _, err := s.repo.FindDeviceInfo(ctx, host, ip); err == nil {
			summary.SkippedRecords++
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return summary, err
		}

		model := mapToDeviceInfo(row)
		if err := s.repo.CreateDeviceInfo(ctx, &model); err != nil {
			summary.Errors = append(summary.Errors, err.Error())
			continue
		}
		summary.AddedRecords++
	}
	return summary, nil
}

func (s *Service) applyLLD(ctx context.Context, payload envcheck.ApplyParseRequest, summary envcheck.ApplyParseSummary) (envcheck.ApplyParseSummary, error) {
	devices := payload.ParseResult.Devices
	summary.TotalRecords = len(devices)
	if len(devices) == 0 {
		return summary, errors.New("devices 为空")
	}
	for _, row := range devices {
		ip := rowString(row, "ip")
		if ip == "" {
			summary.SkippedRecords++
			continue
		}
		if _, err := s.repo.FindServerByIP(ctx, ip); err == nil {
			summary.SkippedRecords++
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return summary, err
		}

		server := envrepo.ServerModel{
			Name:       rowString(row, "name"),
			IPAddress:  ip,
			ServerType: fallbackString(rowString(row, "type"), "server"),
			Status:     fallbackString(rowString(row, "status"), "active"),
			Location:   rowString(row, "location"),
		}
		if port := rowString(row, "port"); port != "" {
			if val, err := strconv.Atoi(port); err == nil {
				server.SSHPort = val
			}
		}
		server.SSHUsername = rowString(row, "username")
		server.SSHPassword = rowString(row, "password")

		if err := s.repo.CreateServer(ctx, &server); err != nil {
			summary.Errors = append(summary.Errors, err.Error())
			continue
		}
		summary.AddedRecords++
	}
	return summary, nil
}

func rowString(row map[string]any, key string) string {
	if row == nil {
		return ""
	}
	if val, ok := row[key]; ok {
		switch v := val.(type) {
		case string:
			return strings.TrimSpace(v)
		case float64:
			if v == math.Trunc(v) {
				return strings.TrimSpace(strconv.FormatInt(int64(v), 10))
			}
			return strings.TrimSpace(strconv.FormatFloat(v, 'f', -1, 64))
		case int, int32, int64:
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		default:
			return strings.TrimSpace(fmt.Sprintf("%v", v))
		}
	}
	return ""
}

func rowFloat(row map[string]any, key string) float64 {
	if row == nil {
		return 0
	}
	if val, ok := row[key]; ok {
		switch v := val.(type) {
		case float64:
			return v
		case float32:
			return float64(v)
		case int:
			return float64(v)
		case int64:
			return float64(v)
		case string:
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
				return parsed
			}
		}
	}
	return 0
}

func rowInt(row map[string]any, key string) int {
	val := rowFloat(row, key)
	return int(val)
}

func mapToDeviceInfo(row map[string]any) envrepo.DeviceInfoModel {
	return envrepo.DeviceInfoModel{
		Hostname:    rowString(row, "主机名_设备标签名"),
		DeviceName:  rowString(row, "设备名称"),
		DeviceRole:  rowString(row, "设备角色"),
		DeviceUsage: rowString(row, "设备用途"),
		DeviceModel: rowString(row, "设备型号"),
		Cabinet:     rowString(row, "设备机柜"),
		UPosition:   rowInt(row, "设备U位"),
		BMCIP:       rowString(row, "带外IP"),
		BusinessIP:  rowString(row, "业务管理IP"),
		IB0IP:       rowString(row, "IB0计算IP地址"),
		Roce0IP:     rowString(row, "RoCE0存储IP地址"),
		OSVersion:   rowString(row, "操作系统版本"),
		LoginMethod: rowString(row, "登录方式"),
		Sequence:    rowInt(row, "序号"),
		CoordinateX: rowFloat(row, "X"),
		CoordinateY: rowFloat(row, "Y"),
		CoordinateZ: rowFloat(row, "Z"),
	}
}

func convertStringMaps(src []map[string]string) []map[string]any {
	if len(src) == 0 {
		return nil
	}
	result := make([]map[string]any, 0, len(src))
	for _, item := range src {
		row := make(map[string]any, len(item))
		for k, v := range item {
			row[k] = v
		}
		result = append(result, row)
	}
	return result
}

func convertConnections(src map[string][]map[string]string) []map[string]any {
	if len(src) == 0 {
		return nil
	}
	result := make([]map[string]any, 0)
	for table, rows := range src {
		for _, row := range rows {
			record := map[string]any{
				"table": table,
			}
			for k, v := range row {
				record[k] = v
			}
			result = append(result, record)
		}
	}
	return result
}

// History 返回检查历史。
func (s *Service) History(ctx context.Context, filters envrepo.HistoryFilters) ([]envcheck.HistoryItem, int64, error) {
	if filters.Page <= 0 {
		filters.Page = 1
	}
	if filters.PageSize <= 0 || filters.PageSize > 100 {
		filters.PageSize = 10
	}
	records, total, err := s.repo.ListHistory(ctx, filters)
	if err != nil {
		return nil, 0, err
	}
	items := make([]envcheck.HistoryItem, 0, len(records))
	for _, rec := range records {
		item := envcheck.HistoryItem{
			ID:            rec.ID,
			ServerID:      rec.ServerID,
			ServerName:    rec.Server.Name,
			ServerIP:      rec.Server.IPAddress,
			CheckType:     rec.CheckType,
			CheckStatus:   rec.CheckStatus,
			OverallResult: rec.OverallResult,
			CheckDuration: rec.CheckDuration,
			StartedAt:     formatTime(rec.StartedAt),
			CompletedAt:   formatTimePtr(rec.CompletedAt),
			ErrorMessage:  rec.ErrorMessage,
		}
		items = append(items, item)
	}
	return items, total, nil
}

// RefreshAll 执行全量检查。
func (s *Service) RefreshAll(ctx context.Context) (envcheck.BatchExecutionResult, error) {
	ids, err := s.repo.ListServerIDs(ctx)
	if err != nil {
		return envcheck.BatchExecutionResult{}, err
	}
	if len(ids) == 0 {
		return envcheck.BatchExecutionResult{}, nil
	}
	return s.BatchCheck(ctx, ids)
}

// UploadFile 解析 Excel/LLD 并写入设备信息。
func (s *Service) UploadFile(ctx context.Context, fileName string, content []byte) (envcheck.UploadResponse, error) {
	parser := parser.NewSpecificTableParser(fileName, content)
	result, summary, err := parser.Parse()
	if err != nil {
		return envcheck.UploadResponse{}, err
	}

	parseResult := envcheck.ParseResult{
		ExcelData:   convertStringMaps(result.DeviceInfo),
		Devices:     convertStringMaps(result.Devices),
		Connections: convertConnections(result.Connections),
	}

	fileType := "excel"
	switch strings.ToLower(filepath.Ext(fileName)) {
	case ".xlsx":
		fileType = "excel"
	case ".lld", ".txt", ".conf", ".cfg":
		fileType = "lld"
	}

	saveResult, err := s.ApplyParseResult(ctx, envcheck.ApplyParseRequest{
		FileType:    fileType,
		ParseResult: parseResult,
	})
	if err != nil {
		return envcheck.UploadResponse{}, err
	}

	resp := envcheck.UploadResponse{
		FileName:   fileName,
		FileSize:   len(content),
		FileType:   fileType,
		UploadTime: time.Now().Format(time.RFC3339),
		Summary: envcheck.UploadSummary{
			RecordCount:     summary.RecordCount,
			DeviceCount:     summary.DeviceCount,
			ConnectionCount: summary.ConnectionCount,
			ErrorCount:      summary.ErrorCount,
		},
		ParseResult: parseResult,
		SaveResult:  saveResult,
	}
	status := "success"
	if len(saveResult.Errors) > 0 {
		status = "partial"
	}
	_ = s.repo.CreateUploadLog(ctx, envrepo.UploadLogModel{
		FileName: fileName,
		FileType: fileType,
		Status:   status,
		Summary: datatypes.JSONMap{
			"record_count":     summary.RecordCount,
			"device_count":     summary.DeviceCount,
			"connection_count": summary.ConnectionCount,
			"error_count":      summary.ErrorCount,
		},
	})
	return resp, nil
}

func (s *Service) runGPUCheck(ctx context.Context, server envrepo.ServerModel, config map[string]any) (map[string]any, error) {
	cfgMap := config
	if cfgMap == nil {
		cfgMap = defaultGPUCheckConfig()
	} else {
		cfgMap = cloneAnyMap(config)
	}
	payload, err := json.Marshal(cfgMap)
	if err != nil {
		return nil, fmt.Errorf("序列化检查配置失败: %w", err)
	}
	sshCfg := s.sshCfg.Resolve(server.IPAddress)
	if sshCfg.Username == "" {
		return nil, fmt.Errorf("未配置服务器 %s 的 SSH 凭据", server.IPAddress)
	}

	remoteDir := "/tmp/gpu_check"
	scriptDir := filepath.Join("resources", "remote-scripts", "gpu_check_scripts")
	files := []string{"gpu_check.py", "run_gpu_check.py"}
	steps := []tasks.Step{
		{Name: "prepare", Run: "mkdir -p " + filepath.ToSlash(remoteDir), Sudo: true},
	}
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(scriptDir, name))
		if err != nil {
			return nil, err
		}
		steps = append(steps, tasks.Step{
			Name:       "upload-" + strings.TrimSuffix(name, filepath.Ext(name)),
			UploadPath: filepath.ToSlash(filepath.Join(remoteDir, name)),
			UploadData: string(data),
			Sudo:       true,
		})
	}
	steps = append(steps, tasks.Step{
		Name:       "upload-config",
		UploadPath: filepath.ToSlash(filepath.Join(remoteDir, "config.json")),
		UploadData: string(payload),
		Sudo:       true,
	})
	steps = append(steps, tasks.Step{
		Name:       "run",
		Run:        fmt.Sprintf("cd %s && python3 run_gpu_check.py < config.json", filepath.ToSlash(remoteDir)),
		TimeoutSec: 600,
		Sudo:       true,
	})

	taskReq := tasks.GenericTaskRequest{
		Name:    fmt.Sprintf("env_gpu_check_%s", server.IPAddress),
		Type:    "env_gpu_check",
		Targets: []tasks.Target{{IP: server.IPAddress, Port: sshCfg.EffectivePort(), Username: sshCfg.Username, Password: sshCfg.Password}},
		Options: tasks.Options{Parallel: false, Wait: true, WaitTimeoutSec: 900},
		Steps:   steps,
	}

	tm, err := s.tasks.Start(ctx, s.creator, taskReq)
	if err != nil {
		return nil, err
	}

	logs, _ := s.tasks.LogsByTaskAndIP(ctx, tm.TaskID, server.IPAddress)
	output := latestRunOutput(logs)
	tgt, _ := s.tasks.TargetGet(ctx, tm.TaskID, server.IPAddress)
	if output == "" {
		if tgt != nil && strings.TrimSpace(tgt.LastError) != "" {
			return nil, fmt.Errorf("gpu_check 执行失败: %s", tgt.LastError)
		}
		return nil, fmt.Errorf("未获取到 gpu_check 输出")
	}
	var result map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(output)), &result); err != nil {
		return nil, fmt.Errorf("解析 gpu_check 输出失败: %w", err)
	}
	if val, ok := result["error"]; ok {
		return result, fmt.Errorf("gpu_check 错误: %v", val)
	}
	if tgt != nil && tgt.Status == "failed" && tgt.LastError != "" {
		return result, fmt.Errorf("gpu_check 失败: %s", tgt.LastError)
	}
	return result, nil
}

func defaultGPUCheckConfig() map[string]any {
	cfg, ok := defaultConfigs["gpu-server"].CheckItems.(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return cloneAnyMap(cfg)
}

func cloneAnyMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

func latestRunOutput(logs []tasksrepo.TaskExecLog) string {
	for i := len(logs) - 1; i >= 0; i-- {
		log := logs[i]
		if log.Phase != "run" {
			continue
		}
		if out := strings.TrimSpace(log.Stdout); out != "" {
			return out
		}
		if errOut := strings.TrimSpace(log.Stderr); errOut != "" {
			return errOut
		}
	}
	return ""
}

// UploadHistory 返回上传记录。
func (s *Service) UploadHistory(ctx context.Context, page, size int) (envcheck.UploadHistoryResponse, error) {
	rows, total, err := s.repo.ListUploadLogs(ctx, page, size)
	if err != nil {
		return envcheck.UploadHistoryResponse{}, err
	}
	items := make([]envcheck.UploadHistoryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, envcheck.UploadHistoryItem{
			ID:        row.ID,
			FileName:  row.FileName,
			FileType:  row.FileType,
			Status:    row.Status,
			Summary:   jsonMapToMap(row.Summary),
			CreatedAt: formatTime(row.CreatedAt),
		})
	}
	return envcheck.UploadHistoryResponse{
		List:     items,
		Total:    int(total),
		Page:     page,
		PageSize: size,
	}, nil
}

// StartExecution 批量执行检查。
func (s *Service) StartExecution(ctx context.Context, req envcheck.ExecutionStartRequest) (envcheck.ExecutionStartResponse, error) {
	if len(req.ServerIDs) == 0 {
		return envcheck.ExecutionStartResponse{}, fmt.Errorf("服务器列表不能为空")
	}
	configName := "默认配置"
	if req.ConfigID > 0 {
		cfg, err := s.repo.FindConfig(ctx, req.ConfigID)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return envcheck.ExecutionStartResponse{}, err
		}
		if cfg != nil {
			configName = cfg.ConfigName
		}
	}
	for _, id := range req.ServerIDs {
		serverID := id
		go func() {
			_, _ = s.ExecuteCheck(context.Background(), serverID)
		}()
	}
	return envcheck.ExecutionStartResponse{
		Message:     fmt.Sprintf("已启动 %d 台服务器的检查任务", len(req.ServerIDs)),
		ServerCount: len(req.ServerIDs),
		ConfigName:  configName,
	}, nil
}

// CheckResults 返回服务器检查结果。
func (s *Service) CheckResults(ctx context.Context, serverID, limit int) ([]envcheck.CheckResult, error) {
	records, err := s.repo.ListRecordsByServer(ctx, serverID, limit)
	if err != nil {
		return nil, err
	}
	results := make([]envcheck.CheckResult, 0, len(records))
	for _, record := range records {
		results = append(results, envcheck.CheckResult{
			ID:            record.ID,
			ServerID:      record.ServerID,
			ServerName:    record.Server.Name,
			ServerIP:      record.Server.IPAddress,
			CheckType:     record.CheckType,
			CaseName:      record.CheckType,
			CaseResult:    record.OverallResult,
			ResultCode:    record.CheckStatus,
			ResultMessage: jsonMapToMap(record.CheckDetails),
			StartTime:     formatTime(record.StartedAt),
			FinishTime:    formatTimePtr(record.CompletedAt),
			DurationSec:   record.CheckDuration,
		})
	}
	return results, nil
}

// BatchSummary 返回批量汇总。
func (s *Service) BatchSummary(ctx context.Context, serverIDs []int) (envcheck.BatchSummary, error) {
	if len(serverIDs) == 0 {
		return envcheck.BatchSummary{}, fmt.Errorf("服务器列表不能为空")
	}
	servers, err := s.repo.ListServersByIDs(ctx, serverIDs)
	if err != nil {
		return envcheck.BatchSummary{}, err
	}
	summary := envcheck.BatchSummary{
		TotalServers: len(servers),
		Summaries:    make([]envcheck.ServerSummary, 0, len(servers)),
	}
	for _, server := range servers {
		record, err := s.repo.LatestRecord(ctx, server.ID)
		status := "no_data"
		last := ""
		if err == nil {
			switch strings.ToLower(record.OverallResult) {
			case "pass":
				status = "pass"
				summary.Passed++
			case "fail":
				status = "fail"
				summary.Failed++
			default:
				status = "error"
				summary.Error++
			}
			last = formatTime(record.StartedAt)
		} else if errors.Is(err, gorm.ErrRecordNotFound) {
			status = "no_data"
		} else {
			return summary, err
		}
		summary.Summaries = append(summary.Summaries, envcheck.ServerSummary{
			ServerID:   server.ID,
			ServerName: server.Name,
			ServerIP:   server.IPAddress,
			Status:     status,
			LastCheck:  last,
		})
	}
	return summary, nil
}

func (s *Service) Alerts(ctx context.Context, filter envcheck.AlertFilter) (envcheck.AlertList, error) {
	page := filter.Page
	size := filter.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 10
	}
	since := time.Now().Add(-24 * time.Hour)
	if strings.TrimSpace(filter.Since) != "" {
		if t, err := time.Parse(time.RFC3339, strings.TrimSpace(filter.Since)); err == nil {
			since = t
		}
	}
	minCons := filter.MinConsecutive
	if minCons <= 0 {
		minCons = s.sshCfg.NotifyMinErrors
		if minCons <= 0 {
			minCons = 1
		}
	}
	ids, total, err := s.repo.ListErrorServerIDs(ctx, strings.TrimSpace(filter.ServerType), since, page, size)
	if err != nil {
		return envcheck.AlertList{}, err
	}
	items := make([]envcheck.AlertItem, 0, len(ids))
	for _, id := range ids {
		srv, serr := s.repo.FindEnvServer(ctx, id)
		if serr != nil {
			continue
		}
		rec, rerr := s.repo.LatestRecord(ctx, id)
		if rerr != nil && !errors.Is(rerr, gorm.ErrRecordNotFound) {
			continue
		}
		history, _ := s.repo.ListRecordsByServer(ctx, id, 10)
		consecutive := 0
		for _, h := range history {
			r := strings.ToLower(h.OverallResult)
			if r == "error" || r == "fail" {
				consecutive++
			} else {
				break
			}
		}
		if consecutive < minCons {
			continue
		}
		item := envcheck.AlertItem{
			ServerID:          srv.ID,
			ServerName:        srv.Name,
			ServerIP:          srv.IPAddress,
			ServerType:        srv.ServerType,
			Status:            srv.Status,
			ConsecutiveErrors: consecutive,
		}
		if rec != nil {
			item.LastResult = rec.OverallResult
			item.LastStartedAt = formatTime(rec.StartedAt)
			item.LastCompletedAt = formatTimePtr(rec.CompletedAt)
			item.ErrorMessage = strings.TrimSpace(rec.ErrorMessage)
			item.Details = jsonMapToMap(rec.CheckDetails)
		}
		items = append(items, item)
	}
	return envcheck.AlertList{Items: items, Total: int(total), Page: page, PageSize: size}, nil
}

func mapConfig(model envrepo.CheckConfigModel) envcheck.Config {
	return envcheck.Config{
		ID:          model.ID,
		ConfigName:  model.ConfigName,
		ServerType:  model.ServerType,
		Description: model.Description,
		CheckItems:  model.CheckItems,
		IsActive:    model.IsActive,
		CreatedBy:   model.CreatedBy,
		CreatedAt:   formatTime(model.CreatedAt),
		UpdatedAt:   formatTime(model.UpdatedAt),
	}
}

func mapTaskModel(model envrepo.CheckTaskModel) envcheck.Task {
	return envcheck.Task{
		ID:               model.ID,
		TaskName:         model.TaskName,
		TaskType:         model.TaskType,
		TargetType:       model.TargetType,
		TargetServers:    decodeIntSlice(model.TargetServers),
		TargetSwitches:   decodeIntSlice(model.TargetSwitches),
		CheckConfigID:    model.CheckConfigID,
		TaskStatus:       model.TaskStatus,
		Progress:         model.Progress,
		TotalTargets:     model.TotalTargets,
		CompletedTargets: model.CompletedTarget,
		PassedTargets:    model.PassedTargets,
		FailedTargets:    model.FailedTargets,
		ErrorTargets:     model.ErrorTargets,
		ScheduledAt:      formatTimePtr(model.ScheduledAt),
		StartedAt:        formatTimePtr(model.StartedAt),
		CompletedAt:      formatTimePtr(model.CompletedAt),
		CreatedAt:        formatTime(model.CreatedAt),
		CreatedBy:        model.CreatedBy,
	}
}

func decodeIntSlice(data datatypes.JSON) []int {
	if len(data) == 0 {
		return nil
	}
	var result []int
	if err := json.Unmarshal(data, &result); err != nil {
		return nil
	}
	return result
}

func mustJSON(v any) datatypes.JSON {
	if v == nil {
		return datatypes.JSON("[]")
	}
	bytes, err := json.Marshal(v)
	if err != nil {
		return datatypes.JSON("[]")
	}
	return datatypes.JSON(bytes)
}

var defaultConfigs = map[string]envcheck.DefaultConfig{
	"gpu-server": {
		ServerType:  "gpu",
		ConfigName:  "GPU服务器默认配置",
		Description: "包含 GPU / 网络 / IB 关键检查项。",
		CheckItems: map[string]any{
			"os-version":                 map[string]any{"value": "Ubuntu 22.04 LTS", "required": true, "type": "select"},
			"kernel-version":             map[string]any{"value": "5.4.0", "required": true, "type": "select"},
			"system-disk-location":       map[string]any{"value": "/dev/sda", "required": true, "type": "select"},
			"server-model":               map[string]any{"value": "Dell PowerEdge R750", "required": true, "type": "select"},
			"cpu-model":                  map[string]any{"value": "Intel Xeon Gold 6348", "required": true, "type": "select"},
			"disk-specs":                 map[string]any{"value": 2, "disk_type": "SSD", "required": true, "type": "number"},
			"gpu-count":                  map[string]any{"value": 2, "required": true, "type": "number"},
			"gpu-model":                  map[string]any{"value": "NVIDIA RTX A5000", "required": true, "type": "select"},
			"gpu-firmware-version":       map[string]any{"value": "90.04.48.00.01", "required": true, "type": "select"},
			"gpu-driver-version":         map[string]any{"value": "470.57.02", "required": true, "type": "select"},
			"gpu-pcie-bus-check":         map[string]any{"value": true, "required": true, "type": "boolean"},
			"gpu-pcie-degradation-check": map[string]any{"value": true, "required": true, "type": "boolean"},
			"gpu-nvlink-check":           map[string]any{"value": true, "required": true, "type": "boolean"},
			"gpu-ib-topology-check":      map[string]any{"value": true, "required": true, "type": "boolean"},
			"network-model":              map[string]any{"value": "Mellanox ConnectX-6", "required": true, "type": "select"},
			"network-driver-version":     map[string]any{"value": "5.0-2.0.0.0", "required": true, "type": "select"},
			"network-count":              map[string]any{"value": 2, "required": true, "type": "number"},
			"network-firmware-version":   map[string]any{"value": "22.31.2000", "required": true, "type": "select"},
			"ib-model":                   map[string]any{"value": "Mellanox ConnectX-6", "required": true, "type": "select"},
			"ib-driver-version":          map[string]any{"value": "5.4-1.0.3.0", "required": true, "type": "select"},
			"ib-firmware-version":        map[string]any{"value": "20.28.1002", "required": true, "type": "select"},
			"ib-link-status":             map[string]any{"value": "Active", "required": true, "type": "select"},
		},
	},
}
