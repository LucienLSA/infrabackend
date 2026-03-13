package server

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/storage"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	storagerepo "aidoc-backend/internal/repo/storage"

	"gorm.io/gorm"
)

var (
	roles = []string{"高性能全闪存储", "对象存储", "存储服务器", "存储设备", "存储"}

	// ErrNotFound 表示未找到对应服务器。
	ErrNotFound = errors.New("storage server not found")
)

// Service 负责存储服务器相关业务。
type Service struct {
    repo      *storagerepo.Repository
    collector *collector
}

// NewService 创建服务。
func NewService(dbClient *database.Client, sshCfg config.SSHConfig) *Service {
	return &Service{
		repo:      storagerepo.NewRepository(dbClient.DB()),
		collector: newCollector(sshCfg),
	}
}

// List 返回存储服务器列表。
func (s *Service) List(ctx context.Context) ([]storage.Server, error) {
    devices, err := s.repo.DeviceInfos(ctx, roles)
    if err != nil {
        return nil, err
    }
    ips := collectIPs(devices)
    data := map[string]storagerepo.StorageServerModel{}
    if len(ips) > 0 {
        if data, err = s.repo.StorageByIPs(ctx, ips); err != nil {
            return nil, err
        }
    }

    result := make([]storage.Server, 0, len(devices))
    seen := make(map[string]struct{})
    for _, dev := range devices {
        ip := pickIP(dev)
        if ip == "" {
            continue
        }
        result = append(result, buildServer(dev, data[ip]))
        seen[ip] = struct{}{}
    }

    if extra, err := s.repo.AllStorages(ctx); err == nil {
        for _, m := range extra {
            if _, ok := seen[m.IPAddress]; ok {
                continue
            }
            if dev, e := s.repo.DeviceByIP(ctx, m.IPAddress); e == nil && isStorageRole(dev.Role) {
                result = append(result, buildServer(dev, m))
            } else {
                result = append(result, buildServerFromModel(m))
            }
        }
    }
    return result, nil
}

// Details 返回指定服务器详情。
// 支持传入 device_info 的数值 ID；若未命中则回退尝试 storage_servers 的数值 ID。
func (s *Service) Details(ctx context.Context, id int) (storage.Server, error) {
    device, err := s.repo.DeviceByID(ctx, id)
    if err == nil {
        if !isStorageRole(device.Role) {
            // 设备存在但不是存储角色，尝试以 storage_servers 主键 ID 回退
            if sm, se := s.repo.StorageByID(ctx, id); se == nil {
                return buildServerFromModel(*sm), nil
            }
            return storage.Server{}, ErrNotFound
        }
        ip := pickIP(device)
        if ip == "" {
            return storage.Server{}, errors.New("无可用 IP")
        }
        model, e := s.repo.FindByIP(ctx, ip)
        if e != nil {
            if errors.Is(e, gorm.ErrRecordNotFound) {
                model = &storagerepo.StorageServerModel{}
            } else {
                return storage.Server{}, e
            }
        }
        return buildServer(device, *model), nil
    }
    // 未找到设备信息时，尝试按 storage_servers 主键 ID 查询
    sm, se := s.repo.StorageByID(ctx, id)
    if se != nil {
        return storage.Server{}, ErrNotFound
    }
    return buildServerFromModel(*sm), nil
}

// DetailsStorageID 通过 storage_servers 的主键 ID 获取详情。
func (s *Service) DetailsStorageID(ctx context.Context, id int) (storage.Server, error) {
    model, err := s.repo.StorageByID(ctx, id)
    if err != nil {
        return storage.Server{}, ErrNotFound
    }
    return buildServerFromModel(*model), nil
}

func (s *Service) DetailsByIP(ctx context.Context, ip string) (storage.Server, error) {
    if strings.TrimSpace(ip) == "" {
        return storage.Server{}, ErrNotFound
    }
    if dev, err := s.repo.DeviceByIP(ctx, ip); err == nil && isStorageRole(dev.Role) {
        model, e := s.repo.FindByIP(ctx, ip)
        if e != nil {
            if errors.Is(e, gorm.ErrRecordNotFound) {
                model = &storagerepo.StorageServerModel{}
            } else {
                return storage.Server{}, e
            }
        }
        return buildServer(dev, *model), nil
    }
    model, err := s.repo.StorageByIP(ctx, ip)
    if err != nil {
        return storage.Server{}, ErrNotFound
    }
    return buildServerFromModel(*model), nil
}

// Stats 返回统计信息。
func (s *Service) Stats(ctx context.Context) (storage.Stats, error) {
	list, err := s.List(ctx)
	if err != nil {
		return storage.Stats{}, err
	}
	var stats storage.Stats
	for _, item := range list {
		stats.Total++
		switch item.Status {
		case "online":
			stats.Online++
		case "offline":
			stats.Offline++
		case "error":
			stats.Error++
		}
	}
	return stats, nil
}

// Refresh 刷新状态。
func (s *Service) Refresh(ctx context.Context, id string) (any, error) {
    if id != "" {
        return s.refreshSingle(ctx, id)
    }
    return s.refreshAll(ctx)
}

func (s *Service) refreshSingle(ctx context.Context, id string) (any, error) {
    intID, atoiErr := strconv.Atoi(id)
    var device storagerepo.DeviceInfo
    var ip string
    if atoiErr == nil {
        d, err := s.repo.DeviceByID(ctx, intID)
        if err != nil {
            return nil, ErrNotFound
        }
        if !isStorageRole(d.Role) {
            return nil, ErrNotFound
        }
        device = d
        ip = pickIP(device)
    } else {
        ip = strings.TrimSpace(id)
        if ip == "" {
            return nil, ErrNotFound
        }
        if d, err := s.repo.DeviceByIP(ctx, ip); err == nil {
            device = d
        } else {
            device = storagerepo.DeviceInfo{ID: 0, Role: "存储", Hostname: "", Name: "", Rack: "", UPosition: 0, BusinessIP: ip, ManageIP: ip}
        }
    }
    if ip == "" {
        return nil, errors.New("无可用 IP")
    }
    var cred sshCredential
    if model, err := s.repo.FindByIP(ctx, ip); err == nil && model != nil {
        cred = sshCredential{IP: ip, Username: model.SSHUsername, Password: model.SSHPassword, Port: model.SSHPort}
    } else {
        cred = sshCredential{IP: ip}
    }
    srvInfo, collectErr := s.collector.collect(cred)
    if err := s.upsert(ctx, device, srvInfo); err != nil {
        return nil, err
    }
    if collectErr != nil {
        return nil, collectErr
    }
    return map[string]any{
        "id":         id,
        "message":    "存储服务器状态已更新",
        "serverInfo": srvInfo,
        "timestamp":  time.Now().Format(time.RFC3339),
    }, nil
}

func (s *Service) refreshAll(ctx context.Context) (any, error) {
	devices, err := s.repo.DeviceInfos(ctx, roles)
	if err != nil {
		return nil, err
	}
	success := 0
	fail := 0
	for _, dev := range devices {
		ip := pickIP(dev)
		if ip == "" {
			fail++
			continue
		}
		var cred sshCredential
		if model, err := s.repo.FindByIP(ctx, ip); err == nil && model != nil {
			cred = sshCredential{IP: ip, Username: model.SSHUsername, Password: model.SSHPassword, Port: model.SSHPort}
		} else {
			cred = sshCredential{IP: ip}
		}
		srvInfo, collectErr := s.collector.collect(cred)
		if err := s.upsert(ctx, dev, srvInfo); err != nil {
			fail++
			continue
		}
		if collectErr == nil && srvInfo.Status == "online" {
			success++
		} else {
			fail++
		}
	}
	return map[string]any{
		"message":      "存储服务器状态已更新",
		"successCount": success,
		"failCount":    fail,
		"timestamp":    time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Service) upsert(ctx context.Context, dev storagerepo.DeviceInfo, info info) error {
    ip := pickIP(dev)
    if ip == "" {
        return errors.New("无可用 IP")
    }
	model, err := s.repo.FindByIP(ctx, ip)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			model = &storagerepo.StorageServerModel{
				IPAddress: ip,
			}
		} else {
			return err
		}
	}

	model.Name = pickName(dev, info.Name, "storage")
	model.Status = info.Status
	model.StorageType = fallback(info.StorageType, dev.Role)
	model.TotalCapacity = info.TotalCapacity
	model.UsedCapacity = info.UsedCapacity
	model.AvailableCapacity = info.AvailableCapacity
	model.OS = info.OS
	model.CPUModel = info.CPUModel
	model.CPUCores = info.CPUCores
	model.TotalMemory = info.TotalMemory
	model.CPUUsage = info.CPUUsage
	model.MemoryUsage = info.MemoryUsage
	model.Temperature = info.Temperature
	model.IOPS = info.IOPS
	model.Throughput = info.Throughput
	model.Latency = info.Latency
	model.PowerStatus = info.PowerStatus
	model.LastUpdate = time.Now()

    return s.repo.Upsert(ctx, model)
}

func buildServer(dev storagerepo.DeviceInfo, model storagerepo.StorageServerModel) storage.Server {
    ip := pickIP(dev)
    lastSeen := ""
    if !model.LastUpdate.IsZero() {
        lastSeen = model.LastUpdate.Format(time.RFC3339)
    }
    return storage.Server{
        ID:            strconv.Itoa(dev.ID),
        Name:          pickName(dev, model.Name, "storage"),
        IP:            ip,
        Status:        fallback(model.Status, "unknown"),
        StorageType:   fallback(model.StorageType, dev.Role),
        TotalCapacity: model.TotalCapacity,
        UsedCapacity:  model.UsedCapacity,
        Available:     model.AvailableCapacity,
        Location:      formatLocation(dev),
        LastSeen:      lastSeen,
        OS:            model.OS,
        CPUModel:      model.CPUModel,
        CPUCores:      model.CPUCores,
        TotalMemory:   model.TotalMemory,
        CPUUsage:      model.CPUUsage,
        MemoryUsage:   model.MemoryUsage,
        Temperature:   model.Temperature,
        IOPS:          model.IOPS,
        Throughput:    model.Throughput,
        Latency:       model.Latency,
        PowerStatus:   model.PowerStatus,
        DeviceRole:    dev.Role,
        Hostname:      dev.Hostname,
        Rack:          dev.Rack,
        UPosition:     dev.UPosition,
        OSVersion:     dev.OSVersion,
        ManagementIP:  dev.ManageIP,
        BusinessIP:    dev.BusinessIP,
    }
}

func buildServerFromModel(model storagerepo.StorageServerModel) storage.Server {
    lastSeen := ""
    if !model.LastUpdate.IsZero() {
        lastSeen = model.LastUpdate.Format(time.RFC3339)
    }
    return storage.Server{
        ID:            model.IPAddress,
        Name:          fallback(model.Name, fmt.Sprintf("storage-%d", model.ID)),
        IP:            model.IPAddress,
        Status:        fallback(model.Status, "unknown"),
        StorageType:   model.StorageType,
        TotalCapacity: model.TotalCapacity,
        UsedCapacity:  model.UsedCapacity,
        Available:     model.AvailableCapacity,
        Location:      "",
        LastSeen:      lastSeen,
        OS:            model.OS,
        CPUModel:      model.CPUModel,
        CPUCores:      model.CPUCores,
        TotalMemory:   model.TotalMemory,
        CPUUsage:      model.CPUUsage,
        MemoryUsage:   model.MemoryUsage,
        Temperature:   model.Temperature,
        IOPS:          model.IOPS,
        Throughput:    model.Throughput,
        Latency:       model.Latency,
        PowerStatus:   model.PowerStatus,
        DeviceRole:    fallback(model.StorageType, "存储"),
        Hostname:      "",
        Rack:          "",
        UPosition:     0,
        OSVersion:     "",
        ManagementIP:  model.IPAddress,
        BusinessIP:    model.IPAddress,
    }
}

func collectIPs(devices []storagerepo.DeviceInfo) []string {
	ips := make([]string, 0, len(devices))
	seen := make(map[string]struct{})
	for _, d := range devices {
		ip := pickIP(d)
		if ip == "" {
			continue
		}
		if _, ok := seen[ip]; ok {
			continue
		}
		seen[ip] = struct{}{}
		ips = append(ips, ip)
	}
	return ips
}

func pickIP(dev storagerepo.DeviceInfo) string {
	if strings.TrimSpace(dev.BusinessIP) != "" {
		return dev.BusinessIP
	}
	return dev.ManageIP
}

func pickName(dev storagerepo.DeviceInfo, fallbackName, prefix string) string {
	if fallbackName != "" {
		return fallbackName
	}
	if dev.Name != "" {
		return dev.Name
	}
	if dev.Hostname != "" {
		return dev.Hostname
	}
	return fmt.Sprintf("%s-%d", prefix, dev.ID)
}

func formatLocation(dev storagerepo.DeviceInfo) string {
	if dev.Rack == "" {
		return dev.Rack
	}
	if dev.UPosition > 0 {
		return fmt.Sprintf("%s U%d", dev.Rack, dev.UPosition)
	}
	return dev.Rack
}

func fallback(values ...string) string {
    for _, v := range values {
        if strings.TrimSpace(v) != "" {
            return v
        }
    }
    return ""
}

func isStorageRole(r string) bool {
    r = strings.TrimSpace(r)
    for _, x := range roles {
        if r == x {
            return true
        }
    }
    return false
}
