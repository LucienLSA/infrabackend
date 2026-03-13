package server

import (
	"context"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/muxi"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	cpuRepo "aidoc-backend/internal/repo/cpu"
	gpusvc "aidoc-backend/internal/service/gpu/gpuserver"
)

// Service 提供沐曦服务器接口。
type Service struct {
	gpuService *gpusvc.Service
	repo       *cpuRepo.Repository
}

// NewService 创建服务。
func NewService(dbClient *database.Client, sshCfg config.SSHConfig) *Service {
	return &Service{
		gpuService: gpusvc.NewService(dbClient, sshCfg),
		repo:       cpuRepo.NewRepository(dbClient.DB()),
	}
}

// List 返回服务器列表。
func (s *Service) List(ctx context.Context) ([]muxi.Server, error) {
	items, err := s.gpuService.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]muxi.Server, 0, len(items))
	for _, item := range items {
		result = append(result, muxi.Server{
			ID:       item.ID,
			Name:     item.Name,
			IP:       item.IP,
			Status:   item.Status,
			GPUModel: item.GPUModel,
			GPUCount: item.GPUCount,
			Memory:   item.Memory,
			Location: item.Location,
			LastSeen: item.LastSeen,
		})
	}
	return result, nil
}

// Stats 统计状态。
func (s *Service) Stats(ctx context.Context) (muxi.Stats, error) {
	list, err := s.List(ctx)
	if err != nil {
		return muxi.Stats{}, err
	}
	stats := muxi.Stats{Total: len(list)}
	for _, server := range list {
		switch strings.ToLower(server.Status) {
		case "online":
			stats.Online++
		case "error":
			stats.Error++
		default:
			stats.Offline++
		}
	}
	return stats, nil
}

// Refresh 调用 GPU 刷新。
func (s *Service) Refresh(ctx context.Context, id string) (any, error) {
	return s.gpuService.Refresh(ctx, id)
}

// Detail 返回服务器详情。
func (s *Service) Detail(ctx context.Context, id string) (muxi.Detail, error) {
	intID, err := strconv.Atoi(id)
	if err != nil {
		return muxi.Detail{}, err
	}
	model, err := s.repo.FindGPUByID(ctx, intID)
	if err != nil {
		return muxi.Detail{}, err
	}
	server := muxi.Server{
		ID:       id,
		Name:     model.Name,
		IP:       model.IPAddress,
		Status:   model.Status,
		GPUModel: model.GPUModel,
		GPUCount: model.GPUCount,
		Memory:   model.Memory,
		Location: model.Location,
		LastSeen: formatTime(model.LastUpdate),
	}
	gpuInfo := map[string]any{
		"gpu_model": model.GPUModel,
		"gpu_count": model.GPUCount,
		"memory":    model.Memory,
	}
	system := map[string]any{
		"cpu":      model.CPUInfo,
		"hostname": model.Name,
	}
	return muxi.Detail{
		Server:        server,
		GPUInfo:       gpuInfo,
		SystemMetrics: system,
	}, nil
}

// Init 占位。
func (s *Service) Init(ctx context.Context) map[string]any {
	return map[string]any{
		"message":   "muxi server init completed",
		"timestamp": time.Now().Format(time.RFC3339),
	}
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format(time.RFC3339)
}
