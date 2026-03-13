package system

import (
	"context"
	"fmt"
	"runtime"
	"time"

	dom "aidoc-backend/internal/domain/system"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	reposl "aidoc-backend/internal/repo/serverlist"
)

type Service struct {
	cfg  *config.Config
	repo *reposl.Repository
}

func NewService(db *database.Client, cfg *config.Config) *Service {
	return &Service{cfg: cfg, repo: reposl.NewRepository(db.DB())}
}

func (s *Service) Status(ctx context.Context) dom.Status {
	base := fmt.Sprintf("ws://%s:%d", s.cfg.HTTP.Host, s.cfg.HTTP.Port)
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	out := dom.Status{
		Status:       "running",
		Version:      s.cfg.App.Version,
		Timestamp:    time.Now().UTC().Format(time.RFC3339),
		WsBaseURL:    base,
		Goroutines:   runtime.NumGoroutine(),
		Alloc:        ms.Alloc,
		HeapAlloc:    ms.HeapAlloc,
		HeapInuse:    ms.HeapInuse,
		StackInuse:   ms.StackInuse,
		NumGC:        ms.NumGC,
		PauseTotalNs: ms.PauseTotalNs,
	}
	out.GpuServersCount = s.countGPU(ctx)
	out.CpuServersCount = s.countCPU(ctx)
	out.StorageServersCount = s.countStorage(ctx)
	return out
}

var (
	rolesGPU     = []string{"H200 GPU服务器"}
	rolesCPU     = []string{"通用服务器"}
	rolesStorage = []string{"高性能全闪存储", "对象存储", "存储服务器", "存储设备", "存储"}
)

func pickIP(info reposl.DeviceInfo) string {
	if info.BusinessIP != "" {
		return info.BusinessIP
	}
	return info.ManageIP
}

func (s *Service) countGPU(ctx context.Context) int {
	devices, err := s.repo.DeviceInfosByRoles(ctx, rolesGPU)
	if err != nil || len(devices) == 0 {
		return 0
	}
	ips := make([]string, 0, len(devices))
	seen := make(map[string]struct{}, len(devices))
	for _, d := range devices {
		ip := pickIP(d)
		if ip == "" {
			continue
		}
		if _, ok := seen[ip]; !ok {
			ips = append(ips, ip)
			seen[ip] = struct{}{}
		}
	}
	byIP, _ := s.repo.GpuServersByIPs(ctx, ips)
	return len(byIP)
}

func (s *Service) countCPU(ctx context.Context) int {
	devices, err := s.repo.DeviceInfosByRoles(ctx, rolesCPU)
	if err != nil || len(devices) == 0 {
		return 0
	}
	ips := make([]string, 0, len(devices))
	seen := make(map[string]struct{}, len(devices))
	for _, d := range devices {
		ip := pickIP(d)
		if ip == "" {
			continue
		}
		if _, ok := seen[ip]; !ok {
			ips = append(ips, ip)
			seen[ip] = struct{}{}
		}
	}
	byIP, _ := s.repo.CpuServersByIPs(ctx, ips)
	return len(byIP)
}

func (s *Service) countStorage(ctx context.Context) int {
	devices, err := s.repo.DeviceInfosByRoles(ctx, rolesStorage)
	if err != nil || len(devices) == 0 {
		return 0
	}
	ips := make([]string, 0, len(devices))
	seen := make(map[string]struct{}, len(devices))
	for _, d := range devices {
		ip := pickIP(d)
		if ip == "" {
			continue
		}
		if _, ok := seen[ip]; !ok {
			ips = append(ips, ip)
			seen[ip] = struct{}{}
		}
	}
	byIP, _ := s.repo.StorageServersByIPs(ctx, ips)
	return len(byIP)
}

func (s *Service) Menu() []dom.MenuItem {
	return []dom.MenuItem{
		{
			ID:   "dashboard",
			Name: "仪表板",
			Path: "/dashboard",
			Icon: "dashboard",
			Children: []dom.MenuItem{
				{ID: "analytics", Name: "分析页", Path: "/dashboard/analytics", Icon: "analytics"},
				{ID: "gpu-server-status", Name: "GPU服务器状态", Path: "/dashboard/gpu-server-status", Icon: "server"},
			},
		},
	}
}
