package connection

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"aidoc-backend/internal/domain/connection"
	"aidoc-backend/internal/pkg/database"
	"aidoc-backend/internal/pkg/exporter"
	parserpkg "aidoc-backend/internal/pkg/parser"
	connectionrepo "aidoc-backend/internal/repo/connection"
)

// Service 负责端接表相关逻辑。
type Service struct {
	repo *connectionrepo.Repository
}

// NewService 创建服务。
func NewService(dbClient *database.Client) *Service {
	return &Service{
		repo: connectionrepo.NewRepository(dbClient.DB()),
	}
}

// Upload 解析端接表并写入数据库。
func (s *Service) Upload(ctx context.Context, fileName string, content []byte) (connection.UploadResult, error) {
	parser := parserpkg.NewSpecificTableParser(fileName, content)
	result, summary, err := parser.Parse()
	if err != nil {
		return connection.UploadResult{}, err
	}

	connModels := make([]connectionrepo.ConnectionInfoModel, 0, len(result.Connections["connection_compute"]))
	for _, row := range result.Connections["connection_compute"] {
		connModels = append(connModels, mapToConnection(row))
	}
	if err := s.repo.SaveConnections(ctx, connModels); err != nil {
		return connection.UploadResult{}, err
	}

	portModels := buildPorts(result.Connections["connection_compute"])
	cableModels := buildCables(result.Connections["connection_compute"])
	deviceModels := buildDevices(result.DeviceInfo)
	_ = s.repo.SavePorts(ctx, portModels)
	_ = s.repo.SaveCables(ctx, cableModels)
	_ = s.repo.SaveDevices(ctx, deviceModels)

	return connection.UploadResult{
		ParseResult: map[string]any{
			"summary": summary,
		},
		SaveResult: map[string]any{
			"connections": len(connModels),
			"ports":       len(portModels),
			"cables":      len(cableModels),
			"devices":     len(deviceModels),
		},
	}, nil
}

func mapToConnection(row map[string]string) connectionrepo.ConnectionInfoModel {
	return connectionrepo.ConnectionInfoModel{
		LocalDevice:    row["本端设备"],
		LocalPort:      row["本端端口"],
		LocalRack:      row["本端机柜"],
		RemoteDevice:   row["对端设备"],
		RemotePort:     row["对端端口"],
		RemoteRack:     row["对端机柜"],
		CableID:        row["线缆编号"],
		ConnectionType: row["连接类型"],
		Status:         "正常",
		CreatedAt:      time.Now(),
	}
}

// ListConnections 返回分页数据。
func (s *Service) ListConnections(ctx context.Context, filter connection.ConnectionFilter) (connection.PageResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Size < 0 || filter.Size > 100 {
		filter.Size = 20
	}
	items, total, err := s.repo.ListConnections(ctx, filter)
	if err != nil {
		return connection.PageResult{}, err
	}
	list := make([]connection.Connection, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Connection{
			ID:             item.ID,
			LocalDevice:    item.LocalDevice,
			LocalPort:      item.LocalPort,
			LocalRack:      item.LocalRack,
			RemoteDevice:   item.RemoteDevice,
			RemotePort:     item.RemotePort,
			RemoteRack:     item.RemoteRack,
			CableID:        item.CableID,
			ConnectionType: item.ConnectionType,
			Status:         item.Status,
			MeasuredLength: item.MeasureLength,
			MatchedLength:  item.MatchLength,
			CreatedAt:      item.CreatedAt.Format(time.RFC3339),
		})
	}
	return connection.PageResult{
		List:     list,
		Total:    int(total),
		Page:     filter.Page,
		PageSize: filter.Size,
	}, nil
}

// Stats 返回综合统计。
func (s *Service) Stats(ctx context.Context) (connection.Stats, error) {
	totalConnections, err := s.repo.CountConnections(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	totalDevices, err := s.repo.CountDevices(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	totalPorts, err := s.repo.CountPorts(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	totalCables, err := s.repo.CountCables(ctx)
	if err != nil {
		return connection.Stats{}, err
	}

	connTypes, err := s.repo.GroupConnectionTypes(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	deviceTypes, err := s.repo.GroupDeviceRoles(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	cabinets, err := s.repo.GroupCabinets(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	portStatus, err := s.repo.GroupPortStatus(ctx)
	if err != nil {
		return connection.Stats{}, err
	}
	lengthSummary, err := s.repo.LengthStats(ctx)
	if err != nil {
		return connection.Stats{}, err
	}

	stats := connection.Stats{
		TotalConnections: int(totalConnections),
		TotalDevices:     int(totalDevices),
		TotalPorts:       int(totalPorts),
		TotalCables:      int(totalCables),
		ConnectionTypes:  make(map[string]int64),
		DeviceTypes:      make(map[string]int64),
		Cabinets:         make(map[string]int64),
		PortStatus:       make(map[string]int64),
		LengthStats: connection.LengthStats{
			AvgMeasured: nullToFloat(lengthSummary.AvgMeasured),
			MaxMeasured: nullToFloat(lengthSummary.MaxMeasured),
			MinMeasured: nullToFloat(lengthSummary.MinMeasured),
			AvgMatched:  nullToFloat(lengthSummary.AvgMatched),
			AvgDistance: nullToFloat(lengthSummary.AvgDistance),
		},
	}

	for _, item := range connTypes {
		if item.Name != "" {
			stats.ConnectionTypes[item.Name] = item.Total
		}
	}
	for _, item := range deviceTypes {
		if item.Name != "" {
			stats.DeviceTypes[item.Name] = item.Total
		}
	}
	for _, item := range cabinets {
		if item.Name != "" {
			stats.Cabinets[item.Name] = item.Total
		}
	}
	for _, item := range portStatus {
		if item.Name != "" {
			stats.PortStatus[item.Name] = item.Total
		}
	}
	return stats, nil
}

// Clear 删除所有连接。
func (s *Service) Clear(ctx context.Context) error {
	return s.repo.ClearConnections(ctx)
}

// ExportConnections 返回全部连接数据。
func (s *Service) ExportConnections(ctx context.Context) ([]connection.Connection, error) {
	items, err := s.repo.ListAllConnections(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]connection.Connection, 0, len(items))
	for _, item := range items {
		result = append(result, connection.Connection{
			ID:             item.ID,
			LocalDevice:    item.LocalDevice,
			LocalPort:      item.LocalPort,
			LocalRack:      item.LocalRack,
			RemoteDevice:   item.RemoteDevice,
			RemotePort:     item.RemotePort,
			RemoteRack:     item.RemoteRack,
			CableID:        item.CableID,
			ConnectionType: item.ConnectionType,
			Status:         item.Status,
			MeasuredLength: item.MeasureLength,
			MatchedLength:  item.MatchLength,
			CreatedAt:      item.CreatedAt.Format(time.RFC3339),
		})
	}
	return result, nil
}

// ExportExcel 导出指定类型的数据。
func (s *Service) ExportExcel(ctx context.Context, dataType string) ([]byte, string, error) {
	switch dataType {
	case "connections":
		items, err := s.ExportConnections(ctx)
		if err != nil {
			return nil, "", err
		}
		rows := make([]map[string]any, 0, len(items))
		for _, item := range items {
			rows = append(rows, map[string]any{
				"本端设备": item.LocalDevice,
				"本端端口": item.LocalPort,
				"本端机柜": item.LocalRack,
				"对端设备": item.RemoteDevice,
				"对端端口": item.RemotePort,
				"对端机柜": item.RemoteRack,
				"线缆编号": item.CableID,
				"连接类型": item.ConnectionType,
				"状态":   item.Status,
				"测算长度": item.MeasuredLength,
				"匹配长度": item.MatchedLength,
			})
		}
		data, err := exporter.WriteSheet([]string{"本端设备", "本端端口", "本端机柜", "对端设备", "对端端口", "对端机柜", "线缆编号", "连接类型", "状态", "测算长度", "匹配长度"}, rows)
		return data, "connections.xlsx", err
	case "devices":
		items, err := s.ExportDevices(ctx)
		if err != nil {
			return nil, "", err
		}
		rows := make([]map[string]any, 0, len(items))
		for _, item := range items {
			rows = append(rows, map[string]any{
				"设备名称": item.DeviceName,
				"设备角色": item.Role,
				"设备机柜": item.Rack,
				"X":    item.X,
				"Y":    item.Y,
				"Z":    item.Z,
			})
		}
		data, err := exporter.WriteSheet([]string{"设备名称", "设备角色", "设备机柜", "X", "Y", "Z"}, rows)
		return data, "devices.xlsx", err
	case "ports":
		items, err := s.ExportPorts(ctx)
		if err != nil {
			return nil, "", err
		}
		rows := make([]map[string]any, 0, len(items))
		for _, item := range items {
			rows = append(rows, map[string]any{
				"设备名":  item.DeviceName,
				"端口名":  item.PortName,
				"端口类型": item.PortType,
				"状态":   item.Status,
				"连接设备": item.PeerDevice,
				"连接端口": item.PeerPort,
			})
		}
		data, err := exporter.WriteSheet([]string{"设备名", "端口名", "端口类型", "状态", "连接设备", "连接端口"}, rows)
		return data, "ports.xlsx", err
	case "cables":
		items, err := s.ExportCables(ctx)
		if err != nil {
			return nil, "", err
		}
		rows := make([]map[string]any, 0, len(items))
		for _, item := range items {
			rows = append(rows, map[string]any{
				"线缆编号": item.CableID,
				"线缆类型": item.CableType,
				"长度":   item.Length,
				"状态":   item.Status,
				"本端设备": item.LocalDevice,
				"本端端口": item.LocalPort,
				"对端设备": item.RemoteDevice,
				"对端端口": item.RemotePort,
			})
		}
		data, err := exporter.WriteSheet([]string{"线缆编号", "线缆类型", "长度", "状态", "本端设备", "本端端口", "对端设备", "对端端口"}, rows)
		return data, "cables.xlsx", err
	default:
		return nil, "", fmt.Errorf("不支持的数据类型: %s", dataType)
	}
}

// ListPorts 返回端口分页数据。
func (s *Service) ListPorts(ctx context.Context, filter connection.ConnectionFilter) (connection.PageResult, error) {
	items, total, err := s.repo.ListPorts(ctx, filter)
	if err != nil {
		return connection.PageResult{}, err
	}
	list := make([]connection.Port, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Port{
			ID:         item.ID,
			DeviceName: item.DeviceName,
			PortName:   item.PortName,
			PortType:   item.PortType,
			Status:     item.Status,
			PeerDevice: item.PeerDevice,
			PeerPort:   item.PeerPort,
			CreatedAt:  item.CreatedAt.Format(time.RFC3339),
		})
	}
	return connection.PageResult{
		List:     list,
		Total:    int(total),
		Page:     filter.Page,
		PageSize: filter.Size,
	}, nil
}

// ListDevices 返回设备数据。
func (s *Service) ListDevices(ctx context.Context, filter connection.ConnectionFilter) (connection.PageResult, error) {
	items, total, err := s.repo.ListDevices(ctx, filter)
	if err != nil {
		return connection.PageResult{}, err
	}
	list := make([]connection.Device, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Device{
			ID:         item.ID,
			DeviceName: item.DeviceName,
			Role:       item.Role,
			Rack:       item.Rack,
			X:          item.X,
			Y:          item.Y,
			Z:          item.Z,
			CreatedAt:  item.CreatedAt.Format(time.RFC3339),
		})
	}
	return connection.PageResult{
		List:     list,
		Total:    int(total),
		Page:     filter.Page,
		PageSize: filter.Size,
	}, nil
}

// ExportDevices 返回设备数据。
func (s *Service) ExportDevices(ctx context.Context) ([]connection.Device, error) {
	filter := connection.ConnectionFilter{Page: 1, Size: 0}
	items, _, err := s.repo.ListDevices(ctx, filter)
	if err != nil {
		return nil, err
	}
	list := make([]connection.Device, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Device{
			ID:         item.ID,
			DeviceName: item.DeviceName,
			Role:       item.Role,
			Rack:       item.Rack,
			X:          item.X,
			Y:          item.Y,
			Z:          item.Z,
			CreatedAt:  item.CreatedAt.Format(time.RFC3339),
		})
	}
	return list, nil
}

// ExportPorts 返回全部端口数据。
func (s *Service) ExportPorts(ctx context.Context) ([]connection.Port, error) {
	filter := connection.ConnectionFilter{Page: 1, Size: 0}
	items, _, err := s.repo.ListPorts(ctx, filter)
	if err != nil {
		return nil, err
	}
	list := make([]connection.Port, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Port{
			ID:         item.ID,
			DeviceName: item.DeviceName,
			PortName:   item.PortName,
			PortType:   item.PortType,
			Status:     item.Status,
			PeerDevice: item.PeerDevice,
			PeerPort:   item.PeerPort,
			CreatedAt:  item.CreatedAt.Format(time.RFC3339),
		})
	}
	return list, nil
}

// ExportCables 返回所有线缆数据。
func (s *Service) ExportCables(ctx context.Context) ([]connection.Cable, error) {
	filter := connection.ConnectionFilter{Page: 1, Size: 0}
	items, _, err := s.repo.ListCables(ctx, filter)
	if err != nil {
		return nil, err
	}
	list := make([]connection.Cable, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Cable{
			ID:           item.ID,
			CableID:      item.CableID,
			CableType:    item.CableType,
			Length:       item.Length,
			Status:       item.Status,
			LocalDevice:  item.LocalDevice,
			LocalPort:    item.LocalPort,
			RemoteDevice: item.RemoteDevice,
			RemotePort:   item.RemotePort,
			CreatedAt:    item.CreatedAt.Format(time.RFC3339),
		})
	}
	return list, nil
}

// ListCables 返回线缆分页数据。
func (s *Service) ListCables(ctx context.Context, filter connection.ConnectionFilter) (connection.PageResult, error) {
	items, total, err := s.repo.ListCables(ctx, filter)
	if err != nil {
		return connection.PageResult{}, err
	}
	list := make([]connection.Cable, 0, len(items))
	for _, item := range items {
		list = append(list, connection.Cable{
			ID:           item.ID,
			CableID:      item.CableID,
			CableType:    item.CableType,
			Length:       item.Length,
			Status:       item.Status,
			LocalDevice:  item.LocalDevice,
			LocalPort:    item.LocalPort,
			RemoteDevice: item.RemoteDevice,
			RemotePort:   item.RemotePort,
			CreatedAt:    item.CreatedAt.Format(time.RFC3339),
		})
	}
	return connection.PageResult{
		List:     list,
		Total:    int(total),
		Page:     filter.Page,
		PageSize: filter.Size,
	}, nil
}

func buildPorts(rows []map[string]string) []connectionrepo.PortInfoModel {
	ports := make(map[string]connectionrepo.PortInfoModel)
	for _, row := range rows {
		localKey := row["本端设备"] + "_" + row["本端端口"]
		if _, ok := ports[localKey]; !ok {
			ports[localKey] = connectionrepo.PortInfoModel{
				DeviceName: row["本端设备"],
				PortName:   row["本端端口"],
				PortType:   "auto",
				Status:     "连接",
				PeerDevice: row["对端设备"],
				PeerPort:   row["对端端口"],
				CreatedAt:  time.Now(),
			}
		}
		remoteKey := row["对端设备"] + "_" + row["对端端口"]
		if _, ok := ports[remoteKey]; !ok {
			ports[remoteKey] = connectionrepo.PortInfoModel{
				DeviceName: row["对端设备"],
				PortName:   row["对端端口"],
				PortType:   "auto",
				Status:     "连接",
				PeerDevice: row["本端设备"],
				PeerPort:   row["本端端口"],
				CreatedAt:  time.Now(),
			}
		}
	}
	list := make([]connectionrepo.PortInfoModel, 0, len(ports))
	for _, port := range ports {
		list = append(list, port)
	}
	return list
}

func buildCables(rows []map[string]string) []connectionrepo.CableInfoModel {
	cables := make(map[string]connectionrepo.CableInfoModel)
	for _, row := range rows {
		cableID := row["线缆编号"]
		if cableID == "" {
			cableID = "CABLE_" + row["本端设备"] + "_" + row["本端端口"] + "_" + row["对端设备"] + "_" + row["对端端口"]
		}
		if _, ok := cables[cableID]; ok {
			continue
		}
		cables[cableID] = connectionrepo.CableInfoModel{
			CableID:      cableID,
			CableType:    "光缆",
			Length:       0,
			Status:       "正常",
			LocalDevice:  row["本端设备"],
			LocalPort:    row["本端端口"],
			RemoteDevice: row["对端设备"],
			RemotePort:   row["对端端口"],
			CreatedAt:    time.Now(),
		}
	}
	list := make([]connectionrepo.CableInfoModel, 0, len(cables))
	for _, cable := range cables {
		list = append(list, cable)
	}
	return list
}

func parseFloat(val string) float64 {
	f, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
	if err != nil {
		return 0
	}
	return f
}

func nullToFloat(val sql.NullFloat64) float64 {
	if val.Valid {
		return val.Float64
	}
	return 0
}

func buildDevices(rows []map[string]string) []connectionrepo.DeviceInfoModel {
	devices := make(map[string]connectionrepo.DeviceInfoModel)
	for _, row := range rows {
		name := row["设备名称"]
		if name == "" {
			continue
		}
		if _, ok := devices[name]; ok {
			continue
		}
		devices[name] = connectionrepo.DeviceInfoModel{
			DeviceName: name,
			Role:       row["设备角色"],
			Rack:       row["设备机柜"],
			X:          parseFloat(row["X"]),
			Y:          parseFloat(row["Y"]),
			Z:          parseFloat(row["Z"]),
			CreatedAt:  time.Now(),
		}
	}
	list := make([]connectionrepo.DeviceInfoModel, 0, len(devices))
	for _, device := range devices {
		list = append(list, device)
	}
	return list
}
