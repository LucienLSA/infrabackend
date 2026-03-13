package cpuserver

import (
	"context"
	"errors"
	"strconv"
	"time"

	cpu "aidoc-backend/internal/domain/cpu/cpuserver"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	cpurepo "aidoc-backend/internal/repo/cpu"
)

// ErrNotFound 表示未找到服务器。
var ErrNotFound = errors.New("cpu server not found")

// Service 负责 CPU 服务器相关业务。
type Service struct {
	repo      *cpurepo.Repository
	collector *collector
}

// NewService 创建服务。
func NewService(dbClient *database.Client, sshCfg config.SSHConfig) *Service {
	return &Service{
		repo:      cpurepo.NewRepository(dbClient.DB()),
		collector: newCollector(sshCfg),
	}
}

// List 返回列表。
func (s *Service) List(ctx context.Context) ([]cpu.Server, error) {
	list, err := s.repo.ListCPU(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]cpu.Server, 0, len(list))
	for _, row := range list {
		lastSeen := ""
		if !row.LastUpdate.IsZero() {
			lastSeen = row.LastUpdate.Format(time.RFC3339)
		}
		items = append(items, cpu.Server{
			ID:       strconv.Itoa(row.ID),
			Name:     row.Name,
			IP:       row.IPAddress,
			Status:   row.Status,
			CPUModel: row.CPUModel,
			CPUCores: row.CPUCores,
			Memory:   row.Memory,
			Location: row.Location,
			LastSeen: lastSeen,
		})
	}
	return items, nil
}

// Stats 返回统计信息。
func (s *Service) Stats(ctx context.Context) (cpu.Stats, error) {
	list, err := s.repo.ListCPU(ctx)
	if err != nil {
		return cpu.Stats{}, err
	}
	stats := cpu.Stats{}
	for _, item := range list {
		stats.Total++
		switch item.Status {
		case "online":
			stats.Online++
		case "offline":
			stats.Offline++
		case "error":
			stats.Error++
		case "maintenance":
			stats.Maintenance++
		}
		stats.TotalCores += item.CPUCores
	}
	return stats, nil
}

// Details 返回详情。
func (s *Service) Details(ctx context.Context, id int) (cpu.Details, error) {
	model, err := s.repo.FindCPUByID(ctx, id)
	if err != nil {
		return cpu.Details{}, ErrNotFound
	}
	lastSeen := ""
	if !model.LastUpdate.IsZero() {
		lastSeen = model.LastUpdate.Format(time.RFC3339)
	}
	return cpu.Details{
		Server: cpu.Server{
			ID:       strconv.Itoa(model.ID),
			Name:     model.Name,
			IP:       model.IPAddress,
			Status:   model.Status,
			CPUModel: model.CPUModel,
			CPUCores: model.CPUCores,
			Memory:   model.Memory,
			Location: model.Location,
			LastSeen: lastSeen,
		},
		OS:             model.OS,
		Kernel:         model.Kernel,
		TotalMemory:    model.TotalMemory,
		DiskCount:      model.DiskCount,
		CPUUsage:       model.CPUUsage,
		MemoryUsage:    model.MemoryUsage,
		DiskUsage:      model.DiskUsage,
		LoadAverage:    model.LoadAverage,
		Uptime:         model.Uptime,
		NetworkInfo:    model.NetworkInfo,
		ProcessesCount: model.ProcessesCount,
		Temperature:    model.Temperature,
		PowerStatus:    model.PowerStatus,
		ServicesStatus: model.ServicesStatus,
		Description:    model.Description,
	}, nil
}

// Refresh 刷新单台或全量。
func (s *Service) Refresh(ctx context.Context, id string) (any, error) {
	if id != "" {
		return s.refreshSingle(ctx, id)
	}
	return s.refreshAll(ctx)
}

func (s *Service) refreshSingle(ctx context.Context, id string) (any, error) {
	intID, err := strconv.Atoi(id)
	if err != nil {
		return nil, err
	}
	model, err := s.repo.FindCPUByID(ctx, intID)
	if err != nil {
		return nil, ErrNotFound
	}
	info, refreshErr := s.collector.collect(sshCredential{
		IP:       model.IPAddress,
		Username: model.SSHUsername,
		Password: model.SSHPassword,
		Port:     model.SSHPort,
	})
	s.applyUpdate(ctx, model.ID, info)
	if refreshErr != nil {
		return nil, refreshErr
	}
	return map[string]any{
		"id":         id,
		"message":    "CPU服务器状态已更新",
		"serverInfo": info,
		"timestamp":  time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Service) refreshAll(ctx context.Context) (any, error) {
	list, err := s.repo.ListCPU(ctx)
	if err != nil {
		return nil, err
	}
	success := 0
	fail := 0
	for _, model := range list {
		info, refreshErr := s.collector.collect(sshCredential{
			IP:       model.IPAddress,
			Username: model.SSHUsername,
			Password: model.SSHPassword,
			Port:     model.SSHPort,
		})
		s.applyUpdate(ctx, model.ID, info)
		if refreshErr != nil || info.Status != "online" {
			fail++
		} else {
			success++
		}
	}
	return map[string]any{
		"message":      "CPU服务器状态已更新",
		"successCount": success,
		"failCount":    fail,
		"timestamp":    time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Service) applyUpdate(ctx context.Context, id int, info info) {
	updates := map[string]any{
		"status":      info.Status,
		"last_update": time.Now(),
	}
	if info.Name != "" {
		updates["name"] = info.Name
	}
	if info.CPUModel != "" {
		updates["cpu_model"] = info.CPUModel
	}
	if info.CPUCores > 0 {
		updates["cpu_cores"] = info.CPUCores
	}
	if info.Memory != "" {
		updates["memory"] = info.Memory
	}
	if info.TotalMemory != "" {
		updates["total_memory"] = info.TotalMemory
	}
	if info.OS != "" {
		updates["os"] = info.OS
	}
	if info.Kernel != "" {
		updates["kernel"] = info.Kernel
	}
	if info.DiskCount > 0 {
		updates["disk_count"] = info.DiskCount
	}
	if info.Description != "" {
		updates["description"] = info.Description
	}
	if info.CPUUsage != "" {
		updates["cpu_usage"] = info.CPUUsage
	}
	if info.MemoryUsage != "" {
		updates["memory_usage"] = info.MemoryUsage
	}
	if info.DiskUsage != "" {
		updates["disk_usage"] = info.DiskUsage
	}
	if info.LoadAverage != "" {
		updates["load_average"] = info.LoadAverage
	}
	if info.Uptime != "" {
		updates["uptime"] = info.Uptime
	}
	if info.NetworkInfo != "" {
		updates["network_info"] = info.NetworkInfo
	}
	if info.ProcessesCount > 0 {
		updates["processes_count"] = info.ProcessesCount
	}
	if info.Temperature != "" {
		updates["temperature"] = info.Temperature
	}
	if info.PowerStatus != "" {
		updates["power_status"] = info.PowerStatus
	}
	if info.ServicesStatus != "" {
		updates["services_status"] = info.ServicesStatus
	}
	_ = s.repo.UpdateCPUFields(ctx, id, updates)
}

func (s *Service) TestConnection(ctx context.Context, id int, ip string) (map[string]any, error) {
	targetIP := ip
	username := ""
	password := ""
	port := 0
	if targetIP == "" && id > 0 {
		model, err := s.repo.FindCPUByID(ctx, id)
		if err != nil {
			return nil, ErrNotFound
		}
		targetIP = model.IPAddress
		username = model.SSHUsername
		password = model.SSHPassword
		port = model.SSHPort
	}
	if targetIP == "" {
		return nil, errors.New("无可用 IP")
	}
	ok, msg := s.collector.test(sshCredential{IP: targetIP, Username: username, Password: password, Port: port})
	return map[string]any{
		"ip":        targetIP,
		"success":   ok,
		"message":   msg,
		"timestamp": time.Now().Format(time.RFC3339),
	}, nil
}
