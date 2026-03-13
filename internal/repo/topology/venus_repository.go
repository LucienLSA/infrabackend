package topology

import (
	"context"

	"aidoc-backend/internal/pkg/venusdb"

	"gorm.io/gorm"
)

// VenusRepository 访问 venus_master 拓扑相关表。
type VenusRepository struct {
	db *gorm.DB
}

// NewVenusRepository 创建仓储，client 为空时返回 nil。
func NewVenusRepository(client *venusdb.Client) *VenusRepository {
	if client == nil {
		return nil
	}
	return &VenusRepository{db: client.DB()}
}

// Node 表示 NodeList 中的行。
type Node struct {
	HostName string
	Type     string
	State    string
	IP       string
}

// LLDPRecord 表示 LldpInfo 中的邻居关系。
type LLDPRecord struct {
	DeviceName     string
	LocalPortDesc  string
	RemoteSysName  string
	RemotePortDesc string
	RemoteManAddr  string
}

// Nic 记录 nic_info 中的网卡。
type Nic struct {
	Hostname   string
	MlxName    string
	NicName    string
	MacAddress string
}

// GpuLink 记录 gpu_topo 中的 GPU/NIC 拓扑。
type GpuLink struct {
	HostName  string
	FromDev   string
	Legend    string
	ToDev     string
	ToDevDesc string
}

// ClusterNode 表示 cluster_nodes 的信息。
type ClusterNode struct {
	Hostname string
	Role     string
	Block    int
	Pod      int
}

func (r *VenusRepository) Nodes(ctx context.Context) ([]Node, error) {
	var rows []nodeListModel
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Node, 0, len(rows))
	for _, row := range rows {
		out = append(out, Node{
			HostName: row.HostName,
			Type:     row.Type,
			State:    row.State,
			IP:       row.Ip,
		})
	}
	return out, nil
}

func (r *VenusRepository) Lldp(ctx context.Context) ([]LLDPRecord, error) {
	var rows []lldpModel
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]LLDPRecord, 0, len(rows))
	for _, row := range rows {
		out = append(out, LLDPRecord{
			DeviceName:     row.DeviceName,
			LocalPortDesc:  row.LldpLocPortDesc,
			RemoteSysName:  row.LldpRemSysName,
			RemotePortDesc: row.LldpRemPortDesc,
			RemoteManAddr:  row.LldpRemManAddr,
		})
	}
	return out, nil
}

func (r *VenusRepository) Nics(ctx context.Context) ([]Nic, error) {
	var rows []nicModel
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Nic, 0, len(rows))
	for _, row := range rows {
		out = append(out, Nic{
			Hostname:   row.Hostname,
			MlxName:    row.MlxName,
			NicName:    row.NicName,
			MacAddress: row.MacAddress,
		})
	}
	return out, nil
}

func (r *VenusRepository) GpuTopo(ctx context.Context) ([]GpuLink, error) {
	var rows []gpuTopoModel
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]GpuLink, 0, len(rows))
	for _, row := range rows {
		out = append(out, GpuLink{
			HostName:  row.HostName,
			FromDev:   row.FromDev,
			Legend:    row.Legend,
			ToDev:     row.ToDev,
			ToDevDesc: row.ToDevDesc,
		})
	}
	return out, nil
}

func (r *VenusRepository) ClusterNodes(ctx context.Context) ([]ClusterNode, error) {
	var rows []clusterNodeModel
	if err := r.db.WithContext(ctx).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ClusterNode, 0, len(rows))
	for _, row := range rows {
		out = append(out, ClusterNode{
			Hostname: row.Hostname,
			Role:     row.Role,
			Block:    row.Block,
			Pod:      row.Pod,
		})
	}
	return out, nil
}

// 表模型定义
type nodeListModel struct {
	HostName string `gorm:"column:host_name"`
	Type     string `gorm:"column:type"`
	State    string `gorm:"column:state"`
	Ip       string `gorm:"column:ip"`
}

func (nodeListModel) TableName() string { return "NodeList" }

type lldpModel struct {
	DeviceName      string `gorm:"column:device_name"`
	LldpLocPortDesc string `gorm:"column:lldp_loc_port_desc"`
	LldpRemSysName  string `gorm:"column:lldp_rem_sys_name"`
	LldpRemPortDesc string `gorm:"column:lldp_rem_port_desc"`
	LldpRemManAddr  string `gorm:"column:lldp_rem_man_addr"`
}

func (lldpModel) TableName() string { return "LldpInfo" }

type nicModel struct {
	Hostname   string `gorm:"column:hostname"`
	MlxName    string `gorm:"column:mlx_name"`
	NicName    string `gorm:"column:nic_name"`
	MacAddress string `gorm:"column:mac_address"`
}

func (nicModel) TableName() string { return "nic_info" }

type gpuTopoModel struct {
	HostName  string `gorm:"column:hostname"`
	FromDev   string `gorm:"column:from_dev"`
	Legend    string `gorm:"column:legend"`
	ToDev     string `gorm:"column:to_dev"`
	ToDevDesc string `gorm:"column:to_dev_desc"`
}

func (gpuTopoModel) TableName() string { return "gpu_topo" }

type clusterNodeModel struct {
	Hostname string `gorm:"column:hostname"`
	Role     string `gorm:"column:role"`
	Block    int    `gorm:"column:block"`
	Pod      int    `gorm:"column:pod"`
}

func (clusterNodeModel) TableName() string { return "cluster_nodes" }
