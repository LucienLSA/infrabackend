package serverlist

import (
	"context"
	"fmt"
	"strings"
	"time"

	domain "aidoc-backend/internal/domain/serverlist"
	"aidoc-backend/internal/pkg/database"
	repo "aidoc-backend/internal/repo/serverlist"
)

var (
	gpuRoles     = []string{"H200 GPU服务器"}
	cpuRoles     = []string{"通用服务器"}
	storageRoles = []string{"高性能全闪存储", "对象存储", "存储服务器", "存储设备", "存储"}
)

// Service 聚合统一服务器列表。
type Service struct {
	repo *repo.Repository
}

// NewService 创建服务。
func NewService(dbClient *database.Client) *Service {
	return &Service{
		repo: repo.NewRepository(dbClient.DB()),
	}
}

// List 返回服务器列表，可按类型与状态过滤。
func (s *Service) List(ctx context.Context, serverType, status string) (domain.ListResult, error) {
	status = strings.ToLower(strings.TrimSpace(status))
	serverType = strings.ToLower(strings.TrimSpace(serverType))

	var all []domain.Server

	if shouldIncludeType(serverType, "gpu") {
		items, err := s.buildGPU(ctx)
		if err != nil {
			return domain.ListResult{}, err
		}
		all = append(all, items...)
	}

	if shouldIncludeType(serverType, "cpu") {
		items, err := s.buildCPU(ctx)
		if err != nil {
			return domain.ListResult{}, err
		}
		all = append(all, items...)
	}

	if shouldIncludeType(serverType, "storage") {
		items, err := s.buildStorage(ctx)
		if err != nil {
			return domain.ListResult{}, err
		}
		all = append(all, items...)
	}

	filtered := make([]domain.Server, 0, len(all))
	for _, item := range all {
		if matchesStatus(status, item.Status) {
			filtered = append(filtered, item)
		}
	}

	result := domain.ListResult{
		Servers:      filtered,
		Total:        len(filtered),
		GPUCount:     countType(all, "gpu"),
		CPUCount:     countType(all, "cpu"),
		StorageCount: countType(all, "storage"),
	}

	return result, nil
}

// Stats 返回服务器统计信息。
func (s *Service) Stats(ctx context.Context) (domain.StatsResult, error) {
	list, err := s.List(ctx, "", "")
	if err != nil {
		return domain.StatsResult{}, err
	}

	online := 0
	for _, item := range list.Servers {
		if isOnline(normalizeStatus(item.Status)) {
			online++
		}
	}

	return domain.StatsResult{
		TotalServers:   len(list.Servers),
		GPUServers:     list.GPUCount,
		CPUServers:     list.CPUCount,
		StorageServers: list.StorageCount,
		OnlineServers:  online,
		OfflineServers: len(list.Servers) - online,
	}, nil
}

func (s *Service) buildGPU(ctx context.Context) ([]domain.Server, error) {
	devices, err := s.repo.DeviceInfosByRoles(ctx, gpuRoles)
	if err != nil {
		return nil, err
	}
	ips := collectIPs(devices)
	data := map[string]repo.GpuServer{}
	if len(ips) > 0 {
		data, err = s.repo.GpuServersByIPs(ctx, ips)
		if err != nil {
			return nil, err
		}
	}
	result := make([]domain.Server, 0, len(devices))
	for _, info := range devices {
		ip := pickIP(info)
		if ip == "" {
			continue
		}
		gpu := data[ip]
		result = append(result, domain.Server{
			ID:        fmt.Sprintf("gpu_%d", info.ID),
			Name:      pickName(info, gpu.Name, "gpu"),
			IP:        ip,
			Type:      "gpu",
			Status:    fallback(gpu.Status, "unknown"),
			CPU:       fallback(gpu.CPUInfo, gpu.CPUModel, "Unknown"),   // Use CPUInfo first, then CPUModel
			Memory:    fallback(gpu.TotalMemory, gpu.Memory, "Unknown"), // Use TotalMemory first, then Memory
			GPU:       fallback(gpu.GPUModel, "H200 GPU"),
			Storage:   formatDisk(gpu.DiskCount),
			OS:        fallback(gpu.OS, "Unknown"),
			Location:  fallback(gpu.Location, info.Cabinet, "Unknown"),
			LastCheck: formatTime(gpu.LastUpdate),
		})
	}
	seen := make(map[string]struct{}, len(result))
	for _, item := range result {
		seen[item.IP] = struct{}{}
	}
	all, err := s.repo.AllGpuServers(ctx)
	if err != nil {
		return nil, err
	}
	for _, gpu := range all {
		if gpu.IPAddress == "" {
			continue
		}
		if _, ok := seen[gpu.IPAddress]; ok {
			continue
		}
		result = append(result, domain.Server{
			ID:        fmt.Sprintf("gpu_%d", gpu.ID),
			Name:      fallback(gpu.Name, fmt.Sprintf("gpu-%d", gpu.ID)),
			IP:        gpu.IPAddress,
			Type:      "gpu",
			Status:    fallback(gpu.Status, "unknown"),
			CPU:       fallback(gpu.CPUInfo, gpu.CPUModel, "Unknown"),   // Use CPUInfo first, then CPUModel
			Memory:    fallback(gpu.TotalMemory, gpu.Memory, "Unknown"), // Use TotalMemory first, then Memory
			GPU:       fallback(gpu.GPUModel, "Unknown"),
			Storage:   formatDisk(gpu.DiskCount),
			OS:        fallback(gpu.OS, "Unknown"),
			Location:  fallback(gpu.Location, "Unknown"),
			LastCheck: formatTime(gpu.LastUpdate),
		})
	}
	return result, nil
}

func (s *Service) buildCPU(ctx context.Context) ([]domain.Server, error) {
	devices, err := s.repo.DeviceInfosByRoles(ctx, cpuRoles)
	if err != nil {
		return nil, err
	}
	ips := collectIPs(devices)
	data := map[string]repo.CpuServer{}
	if len(ips) > 0 {
		data, err = s.repo.CpuServersByIPs(ctx, ips)
		if err != nil {
			return nil, err
		}
	}
	result := make([]domain.Server, 0, len(devices))
	for _, info := range devices {
		ip := pickIP(info)
		if ip == "" {
			continue
		}
		cpu := data[ip]
		result = append(result, domain.Server{
			ID:        fmt.Sprintf("cpu_%d", info.ID),
			Name:      pickName(info, cpu.Name, "cpu"),
			IP:        ip,
			Type:      "cpu",
			Status:    fallback(cpu.Status, "unknown"),
			CPU:       fallback(cpu.CPUInfo, cpu.CPUModel, "Unknown"),   // Try CPUInfo first, then CPUModel
			Memory:    fallback(cpu.TotalMemory, cpu.Memory, "Unknown"), // Try TotalMemory first, then Memory
			GPU:       "N/A",
			Storage:   formatDisk(cpu.DiskCount),
			OS:        fallback(cpu.OS, "Unknown"),
			Location:  fallback(cpu.Location, info.Cabinet, "Unknown"),
			LastCheck: formatTime(cpu.LastUpdate),
		})
	}
	seen := make(map[string]struct{}, len(result))
	for _, item := range result {
		seen[item.IP] = struct{}{}
	}
	all, err := s.repo.AllCpuServers(ctx)
	if err != nil {
		return nil, err
	}
	for _, cpu := range all {
		if cpu.IPAddress == "" {
			continue
		}
		if _, ok := seen[cpu.IPAddress]; ok {
			continue
		}
		result = append(result, domain.Server{
			ID:        fmt.Sprintf("cpu_%d", cpu.ID),
			Name:      fallback(cpu.Name, fmt.Sprintf("cpu-%d", cpu.ID)),
			IP:        cpu.IPAddress,
			Type:      "cpu",
			Status:    fallback(cpu.Status, "unknown"),
			CPU:       fallback(cpu.CPUInfo, cpu.CPUModel, "Unknown"),   // Try CPUInfo first, then CPUModel
			Memory:    fallback(cpu.TotalMemory, cpu.Memory, "Unknown"), // Try TotalMemory first, then Memory
			GPU:       "N/A",
			Storage:   formatDisk(cpu.DiskCount),
			OS:        fallback(cpu.OS, "Unknown"),
			Location:  fallback(cpu.Location, "Unknown"),
			LastCheck: formatTime(cpu.LastUpdate),
		})
	}
	return result, nil
}

func (s *Service) buildStorage(ctx context.Context) ([]domain.Server, error) {
	devices, err := s.repo.DeviceInfosByRoles(ctx, storageRoles)
	if err != nil {
		return nil, err
	}
	ips := collectIPs(devices)
	data := map[string]repo.StorageServer{}
	if len(ips) > 0 {
		data, err = s.repo.StorageServersByIPs(ctx, ips)
		if err != nil {
			return nil, err
		}
	}
	result := make([]domain.Server, 0, len(devices))
	for _, info := range devices {
		ip := pickIP(info)
		if ip == "" {
			continue
		}
		storage := data[ip]
		result = append(result, domain.Server{
			ID:        fmt.Sprintf("storage_%d", info.ID),
			Name:      pickName(info, storage.Name, "storage"),
			IP:        ip,
			Type:      "storage",
			Status:    fallback(storage.Status, "unknown"),
			CPU:       fallback(storage.CPUInfo, storage.CPUModel, "Unknown"),   // Try CPUInfo first, then CPUModel
			Memory:    fallback(storage.TotalMemory, storage.Memory, "Unknown"), // Try TotalMemory first, then Memory
			GPU:       "N/A",
			Storage:   fallback(storage.TotalCapacity, "Unknown"),
			OS:        fallback(storage.OS, "Unknown"),
			Location:  fallback(storage.Location, info.Cabinet, "Unknown"),
			LastCheck: formatTime(storage.LastUpdate),
		})
	}
	seen := make(map[string]struct{}, len(result))
	for _, item := range result {
		seen[item.IP] = struct{}{}
	}
	all, err := s.repo.AllStorageServers(ctx)
	if err != nil {
		return nil, err
	}
	for _, storage := range all {
		if storage.IPAddress == "" {
			continue
		}
		if _, ok := seen[storage.IPAddress]; ok {
			continue
		}
		result = append(result, domain.Server{
			ID:        fmt.Sprintf("storage_%d", storage.ID),
			Name:      fallback(storage.Name, fmt.Sprintf("storage-%d", storage.ID)),
			IP:        storage.IPAddress,
			Type:      "storage",
			Status:    fallback(storage.Status, "unknown"),
			CPU:       fallback(storage.CPUInfo, storage.CPUModel, "Unknown"),   // Try CPUInfo first, then CPUModel
			Memory:    fallback(storage.TotalMemory, storage.Memory, "Unknown"), // Try TotalMemory first, then Memory
			GPU:       "N/A",
			Storage:   fallback(storage.TotalCapacity, "Unknown"),
			OS:        fallback(storage.OS, "Unknown"),
			Location:  fallback(storage.Location, "Unknown"),
			LastCheck: formatTime(storage.LastUpdate),
		})
	}
	return result, nil
}

func collectIPs(devices []repo.DeviceInfo) []string {
	set := make(map[string]struct{}, len(devices))
	for _, info := range devices {
		ip := pickIP(info)
		if ip == "" {
			continue
		}
		set[ip] = struct{}{}
	}
	ips := make([]string, 0, len(set))
	for ip := range set {
		ips = append(ips, ip)
	}
	return ips
}

func pickIP(info repo.DeviceInfo) string {
	if info.BusinessIP != "" {
		return info.BusinessIP
	}
	return info.ManageIP
}

func pickName(info repo.DeviceInfo, primary string, fallbackPrefix string) string {
	if primary != "" {
		return primary
	}
	if info.DeviceName != "" {
		return info.DeviceName
	}
	if info.Hostname != "" {
		return info.Hostname
	}
	return fmt.Sprintf("%s-%d", fallbackPrefix, info.ID)
}

func formatDisk(count int) string {
	if count > 0 {
		return fmt.Sprintf("%d disks", count)
	}
	return "Unknown"
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return "Never"
	}
	return t.Format("2006-01-02 15:04:05")
}

func fallback(values ...string) string {
	for _, val := range values {
		if strings.TrimSpace(val) != "" {
			return val
		}
	}
	return ""
}

func shouldIncludeType(filter, target string) bool {
	return filter == "" || filter == "all" || filter == target
}

func matchesStatus(filter, status string) bool {
	if filter == "" || filter == "all" {
		return true
	}
	s := normalizeStatus(status)
	f := strings.ToLower(filter)
	if f == "online" {
		return isOnline(s)
	}
	if f == "offline" {
		return isOffline(s)
	}
	return s == f
}

func countType(items []domain.Server, target string) int {
	count := 0
	for _, item := range items {
		if item.Type == target {
			count++
		}
	}
	return count
}

func normalizeStatus(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case "online", "up", "running", "active":
		return "online"
	case "offline", "down", "stopped":
		return "offline"
	case "unknown", "", "n/a":
		return "unknown"
	default:
		return v
	}
}

func isOnline(s string) bool {
	return s == "online"
}

func isOffline(s string) bool {
	return s == "offline"
}
