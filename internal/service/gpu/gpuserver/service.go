package gpuserver

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	gpu "aidoc-backend/internal/domain/gpu/gpuserver"
	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/database"
	cpuRepo "aidoc-backend/internal/repo/cpu"
	serverlistrepo "aidoc-backend/internal/repo/serverlist"
)

// Service 负责 GPU 服务器列表等操作。
type Service struct {
	repo      *cpuRepo.Repository
	collector *collector
	srvrepo   *serverlistrepo.Repository
}

// ErrNotFound 表示未找到服务器。
var ErrNotFound = errors.New("gpu server not found")

// ErrNotGpuServer 表示设备不属于 GPU 服务器表
var ErrNotGpuServer = errors.New("not a GPU server")

// NewService 创建服务。
func NewService(dbClient *database.Client, sshCfg config.SSHConfig) *Service {
	return &Service{
		repo:      cpuRepo.NewRepository(dbClient.DB()),
		collector: newCollector(sshCfg),
		srvrepo:   serverlistrepo.NewRepository(dbClient.DB()),
	}
}

// List returns all GPU servers.
func (s *Service) List(ctx context.Context) ([]gpu.Server, error) {
	rows, err := s.repo.ListGPU(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]gpu.Server, 0, len(rows))
	for _, row := range rows {
		lastSeen := ""
		if !row.LastUpdate.IsZero() {
			lastSeen = row.LastUpdate.UTC().Format("2006-01-02T15:04:05Z07:00")
		}
		items = append(items, gpu.Server{
			ID:          toStringID(row.ID),
			Name:        row.Name,
			IP:          row.IPAddress,
			SSHUsername: row.SSHUsername,
			SSHPassword: row.SSHPassword,
			SSHPort:     row.SSHPort,
			GPUType:     row.GPUType,
			Status:      row.Status,
			GPUCount:    row.GPUCount,
			GPUModel:    row.GPUModel,
			Memory:      row.TotalMemory,                     // Using TotalMemory instead of Memory
			CPUInfo:     fallback(row.CPUInfo, row.CPUModel), // Fallback to CPUModel if CPUInfo is not set
			Location:    fallback(row.Description, row.Location),
			LastSeen:    lastSeen,

			// Out-of-band management fields
			OobIP:       row.OobIP,
			OobUsername: row.OobUsername,
			OobPassword: row.OobPassword,
		})
	}
	return items, nil
}

// Refresh 刷新 GPU 服务器状态。
func (s *Service) Refresh(ctx context.Context, id string) (any, error) {
	if strings.TrimSpace(id) != "" {
		return s.refreshSingle(ctx, id)
	}
	return s.refreshAll(ctx)
}

func (s *Service) refreshSingle(ctx context.Context, id string) (any, error) {
	intID, err := strconv.Atoi(id)
	if err != nil {
		return nil, err
	}
	model, err := s.repo.FindGPUByID(ctx, intID)
	if err != nil {
		return nil, ErrNotFound
	}
	info, refreshErr := s.refreshOne(ctx, model)
	if refreshErr != nil {
		return nil, refreshErr
	}
	return map[string]any{
		"id":         id,
		"message":    "服务器状态已更新",
		"serverInfo": info,
		"timestamp":  time.Now().Format(time.RFC3339),
	}, nil
}

func (s *Service) refreshAll(ctx context.Context) (any, error) {
	servers, err := s.repo.ListGPU(ctx)
	if err != nil {
		return nil, err
	}
	successCount := 0
	failCount := 0
	errs := make([]map[string]any, 0)
	for _, server := range servers {
		info, refreshErr := s.refreshOne(ctx, &server)
		if refreshErr != nil || info.Status != "online" {
			failCount++
			msg := ""
			if refreshErr != nil {
				msg = refreshErr.Error()
			}
			if msg == "" {
				msg = strings.TrimSpace(info.Description)
			}
			errs = append(errs, map[string]any{"id": server.ID, "ip": server.IPAddress, "name": server.Name, "error": msg})
			continue
		}
		successCount++
	}
	return map[string]any{
		"message":      "服务器状态已更新",
		"successCount": successCount,
		"failCount":    failCount,
		"timestamp":    time.Now().Format(time.RFC3339),
		"errors":       errs,
	}, nil
}

func (s *Service) Stats(ctx context.Context) ([]gpu.Details, error) {
	rows, err := s.repo.ListGPU(ctx)
	if err != nil {
		return nil, err
	}

	detailsList := make([]gpu.Details, 0, len(rows))

	for _, r := range rows {
		// 为每个服务器获取详细信息
		det, err := s.Details(ctx, strconv.Itoa(r.ID))
		if err != nil {
			// 如果获取详细信息失败，使用基本信息创建一个Details对象
			det = gpu.Details{
				ID:             strconv.Itoa(r.ID),
				Name:           r.Name,
				IP:             r.IPAddress,
				Status:         r.Status,
				GPUCount:       r.GPUCount,
				GPUModel:       r.GPUModel,
				Memory:         r.TotalMemory,
				CPUInfo:        fallback(r.CPUInfo, r.CPUModel),
				Location:       fallback(r.Description, r.Location),
				LastSeen:       "",
				ServerType:     "GPU",
				DeviceRole:     "",
				Hostname:       "",
				DeviceName:     "",
				Rack:           "",
				UPosition:      nil,
				OSVersion:      "",
				LoginMethod:    "",
				GPUUsage:       "",
				MemoryUsage:    "",
				Temperature:    "",
				PowerUsage:     "",
				FanSpeed:       "",
				Uptime:         "",
				ProcessesCount: 0,
				DriverVersion:  "",
				CUDAVersion:    "",
				OobIP:          r.OobIP,
				OobUsername:    r.OobUsername,
				OobPassword:    r.OobPassword,
			}
			if !r.LastUpdate.IsZero() {
				det.LastSeen = r.LastUpdate.UTC().Format("2006-01-02T15:04:05Z07:00")
			}
		}
		detailsList = append(detailsList, det)
	}

	return detailsList, nil
}

func (s *Service) Details(ctx context.Context, id string) (gpu.Details, error) {
	intID, err := strconv.Atoi(strings.TrimSpace(id))
	if err != nil {
		return gpu.Details{}, err
	}

	// 首先尝试直接从gpu_servers表获取数据（与List方法保持一致）
	gs, err := s.repo.FindGPUByID(ctx, intID)
	if err != nil {
		// 如果在gpu_servers表中找不到，再尝试从device_info表获取
		dev, err := s.srvrepo.DeviceInfoByID(ctx, intID)
		if err != nil {
			// 如果设备不存在，返回 ErrNotFound
			return gpu.Details{}, ErrNotFound
		}
		ip := strings.TrimSpace(fallback(dev.BusinessIP, dev.ManageIP))
		if ip == "" {
			// 如果设备没有IP地址，也无法作为GPU服务器
			return gpu.Details{}, ErrNotGpuServer
		}
		gsMap, err := s.srvrepo.GpuServersByIPs(ctx, []string{ip})
		if err != nil {
			return gpu.Details{}, err
		}
		gsModel, ok := gsMap[ip]
		if !ok {
			// 设备存在，但在GPU服务器表中找不到对应记录
			// 只从数据库中获取信息，不进行SSH收集
			result := gpu.Details{
				ID:             toStringID(dev.ID),
				Name:           fallback(dev.DeviceName, dev.Hostname, "gpu-"+toStringID(dev.ID)),
				IP:             ip,
				BusinessIP:     dev.BusinessIP,
				ManagementIP:   dev.ManageIP,
				GPUCount:       0,
				GPUModel:       "",
				Memory:         "",
				CPUInfo:        dev.OperationSys,
				Location:       "",
				OS:             dev.OperationSys,
				Kernel:         "",
				TotalMemory:    "",
				CPUCores:       0,
				Status:         "unknown",
				LastSeen:       "",
				ServerType:     "GPU服务器",
				DeviceRole:     dev.DeviceRole,
				Hostname:       dev.Hostname,
				DeviceName:     dev.DeviceName,
				Rack:           dev.Cabinet,
				UPosition:      "",
				OSVersion:      dev.OperationSys,
				LoginMethod:    "",
				GPUUsage:       "",
				MemoryUsage:    "",
				Temperature:    "",
				PowerUsage:     "",
				FanSpeed:       "",
				Uptime:         "",
				ProcessesCount: 0,
				DriverVersion:  "",
				CUDAVersion:    "",

				// Out-of-band management fields
				OobIP:       "",
				OobUsername: "",
				OobPassword: "",
			}
			return result, nil
		}
		// 从device_info和gpu_servers表构建详情，只使用数据库中的数据
		result := gpu.Details{
			ID:             toStringID(dev.ID),
			Name:           fallback(dev.DeviceName, dev.Hostname, "gpu-"+toStringID(dev.ID)),
			IP:             ip,
			BusinessIP:     dev.BusinessIP,
			ManagementIP:   dev.ManageIP,
			GPUCount:       gsModel.GPUCount,
			GPUModel:       gsModel.GPUModel,
			Memory:         fallback(gsModel.Memory, gsModel.TotalMemory),
			CPUInfo:        fallback(gsModel.CPUInfo, gsModel.CPUModel, dev.OperationSys),
			Location:       gsModel.Location,
			OS:             gsModel.OS,
			Kernel:         gsModel.Kernel,
			TotalMemory:    gsModel.TotalMemory,
			CPUCores:       gsModel.CPUCores,
			Status:         normalizeStatus(gsModel.Status),
			LastSeen:       timeToRFC3339(gsModel.LastUpdate),
			ServerType:     "GPU服务器",
			DeviceRole:     dev.DeviceRole,
			Hostname:       dev.Hostname,
			DeviceName:     dev.DeviceName,
			Rack:           dev.Cabinet,
			UPosition:      "",
			OSVersion:      fallback(gsModel.OS, dev.OperationSys),
			LoginMethod:    "",
			GPUUsage:       gsModel.GPUUsage,
			MemoryUsage:    gsModel.MemoryUsage,
			Temperature:    gsModel.Temperature,
			PowerUsage:     gsModel.PowerStatus,
			FanSpeed:       "",
			Uptime:         gsModel.Uptime,
			ProcessesCount: gsModel.ProcessesCount,
			DriverVersion:  gsModel.DriverVersion,
			CUDAVersion:    gsModel.CudaVersion,

			// Out-of-band management fields
			OobIP:       gsModel.OobIP,
			OobUsername: gsModel.OobUsername,
			OobPassword: gsModel.OobPassword,
		}
		return result, nil
	}

	// 如果直接从gpu_servers表获取到了数据，使用该数据构建详情，只使用数据库中的数据
	ip := strings.TrimSpace(gs.IPAddress)
	if ip == "" {
		// 如果没有IP地址，无法作为GPU服务器
		return gpu.Details{}, ErrNotGpuServer
	}

	// 尝试通过DeviceInfoID关联获取device_info表中的数据
	var dev serverlistrepo.DeviceInfo
	var devErr error
	if gs.DeviceInfoID > 0 {
		dev, devErr = s.srvrepo.DeviceInfoByID(ctx, gs.DeviceInfoID)
	}

	// 尝试从gpu_servers表中获取数据
	var gsModel serverlistrepo.GpuServer
	var gsModelErr error
	if ip != "" {
		gsMap, err := s.srvrepo.GpuServersByIPs(ctx, []string{ip})
		if err == nil {
			if gpuServer, ok := gsMap[ip]; ok {
				gsModel = gpuServer
				gsModelErr = nil
			} else {
				gsModelErr = ErrNotGpuServer
			}
		} else {
			gsModelErr = err
		}
	}

	// 只从数据库中获取信息，不进行SSH收集
	result := gpu.Details{
		ID:             toStringID(gs.ID),
		Name:           fallback(gs.Name, "gpu-"+toStringID(gs.ID)),
		IP:             ip,
		BusinessIP:     "",
		ManagementIP:   gs.OobIP,
		GPUCount:       gs.GPUCount,
		GPUModel:       gs.GPUModel,
		Memory:         fallback(gs.Memory, gs.TotalMemory),
		CPUInfo:        fallback(gs.CPUInfo, gs.CPUModel),
		Location:       gs.Location,
		OS:             gs.OS,
		Kernel:         gs.Kernel,
		TotalMemory:    gs.TotalMemory,
		CPUCores:       gs.CPUCores,
		Status:         normalizeStatus(gs.Status),
		LastSeen:       timeToRFC3339(gs.LastUpdate),
		ServerType:     "GPU服务器",
		DeviceRole:     "",
		Hostname:       "",
		DeviceName:     gs.Name,
		Rack:           "",
		UPosition:      "",
		OSVersion:      gs.OS,
		LoginMethod:    "",
		GPUUsage:       gs.GPUUsage,
		MemoryUsage:    gs.MemoryUsage,
		Temperature:    gs.Temperature,
		PowerUsage:     gs.PowerStatus,
		FanSpeed:       "",
		Uptime:         gs.Uptime,
		ProcessesCount: gs.ProcessesCount,
		DriverVersion:  "",
		CUDAVersion:    "",

		// Out-of-band management fields
		OobIP:       gs.OobIP,
		OobUsername: gs.OobUsername,
		OobPassword: gs.OobPassword,
	}

	// 如果成功获取到gpu_servers表中的数据，补充驱动版本信息
	if gsModelErr == nil {
		result.DriverVersion = gsModel.DriverVersion
		result.CUDAVersion = gsModel.CudaVersion
	}

	// 如果成功获取到device_info表中的数据，补充更多详细信息
	if devErr == nil {
		result.BusinessIP = fallback(dev.BusinessIP, result.BusinessIP)
		result.ManagementIP = fallback(dev.ManageIP, result.ManagementIP)
		result.DeviceRole = fallback(dev.DeviceRole, result.DeviceRole)
		result.Hostname = fallback(dev.Hostname, result.Hostname)
		result.DeviceName = fallback(dev.DeviceName, result.DeviceName)
		result.Rack = fallback(dev.Cabinet, result.Rack)
		result.OSVersion = fallback(dev.OperationSys, result.OSVersion)
		result.CPUInfo = fallback(result.CPUInfo, dev.OperationSys)
	}

	return result, nil
}

func (s *Service) refreshOne(ctx context.Context, model *cpuRepo.ServerModel) (serverInfo, error) {
	info, err := s.collector.collect(model.IPAddress, model.SSHUsername, model.SSHPassword)
	if err != nil {
		// 标记状态为 error
		info.Status = "error"
		if info.Description == "" {
			info.Description = err.Error()
		}
	}

	// 收集详细信息
	det, _ := s.collector.collectDetails(model.IPAddress, model.SSHUsername, model.SSHPassword)

	updates := map[string]any{
		"status":      info.Status,
		"last_update": time.Now(),
	}
	if info.Name != "" {
		updates["name"] = info.Name
	}
	if info.GPUCount > 0 {
		updates["gpu_count"] = info.GPUCount
	}
	if info.GPUModel != "" {
		updates["gpu_model"] = info.GPUModel
	}
	if info.Memory != "" {
		updates["total_memory"] = info.Memory // Store memory in total_memory field
	}
	if info.CPUInfo != "" {
		updates["cpu_info"] = info.CPUInfo
	}
	if info.CPUCores > 0 {
		updates["cpu_cores"] = info.CPUCores
	}
	if info.OS != "" {
		updates["os"] = info.OS
	}
	if info.Kernel != "" {
		updates["kernel"] = info.Kernel
	}
	if info.Description != "" {
		updates["description"] = info.Description
	}

	// 添加详细信息到更新中
	if det.GPUUsage != "" {
		updates["gpu_usage"] = det.GPUUsage
	}
	if det.MemoryUsage != "" {
		updates["memory_usage"] = det.MemoryUsage
	}
	if det.PowerUsage != "" {
		updates["power_status"] = det.PowerUsage
	}
	if det.Temperature != "" {
		updates["temperature"] = det.Temperature
	}
	if det.Uptime != "" {
		updates["uptime"] = det.Uptime
	}
	if det.ProcessesCount > 0 {
		updates["processes_count"] = det.ProcessesCount
	}
	if det.DriverVersion != "" {
		updates["driver_version"] = det.DriverVersion
	}
	if det.CUDAVersion != "" {
		updates["cuda_version"] = det.CUDAVersion
	}

	if updateErr := s.repo.UpdateGPUFields(ctx, model.ID, updates); updateErr != nil && err == nil {
		err = updateErr
	}
	return info, err
}

func toStringID(id int) string {
	return strconv.Itoa(id)
}

func fallback(values ...string) string {
	for _, val := range values {
		if strings.TrimSpace(val) != "" {
			return val
		}
	}
	return ""
}

func fallbackInt(values ...int) int {
	for _, val := range values {
		if val != 0 {
			return val
		}
	}
	return 0
}

func timeToRFC3339(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05Z07:00")
}

func normalizeStatus(s string) string {
	v := strings.ToLower(strings.TrimSpace(s))
	switch v {
	case "online", "up", "running", "active":
		return "online"
	case "offline", "down", "stopped":
		return "offline"
	case "error", "failed":
		return "error"
	case "maintenance", "maintain":
		return "maintenance"
	case "", "unknown", "n/a":
		return "unknown"
	default:
		return v
	}
}

// Init 初始化GPU服务器模块，返回初始化信息。
func (s *Service) Init(ctx context.Context) map[string]any {
	return map[string]any{
		"message":   "GPU server module initialized successfully",
		"timestamp": time.Now().Format(time.RFC3339),
		"total_gpu_servers": func() int {
			servers, err := s.List(ctx)
			if err != nil {
				return 0
			}
			return len(servers)
		}(),
	}
}
