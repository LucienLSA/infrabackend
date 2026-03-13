package topology

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"

	"aidoc-backend/internal/domain/topology"
	topologyrepo "aidoc-backend/internal/repo/topology"
)

// Service 提供拓扑检查能力。
type Service struct {
	repo repository
}

type repository interface {
	Nodes(ctx context.Context) ([]topologyrepo.Node, error)
	Lldp(ctx context.Context) ([]topologyrepo.LLDPRecord, error)
	Nics(ctx context.Context) ([]topologyrepo.Nic, error)
	GpuTopo(ctx context.Context) ([]topologyrepo.GpuLink, error)
	ClusterNodes(ctx context.Context) ([]topologyrepo.ClusterNode, error)
}

// NewService 创建拓扑检查服务。
func NewService(repo repository) *Service {
	return &Service{repo: repo}
}

// Check 执行拓扑检查：通过 LLDP + 网卡映射 + GPU 拓扑校验 leaf->server 链路。
func (s *Service) Check(ctx context.Context) (topology.CheckResult, error) {
	if s.repo == nil {
		return topology.CheckResult{}, errors.New("未配置拓扑数据源")
	}

	nodes, err := s.repo.Nodes(ctx)
	if err != nil {
		return topology.CheckResult{}, fmt.Errorf("读取 NodeList 失败: %w", err)
	}
	lldps, err := s.repo.Lldp(ctx)
	if err != nil {
		return topology.CheckResult{}, fmt.Errorf("读取 LldpInfo 失败: %w", err)
	}
	nics, err := s.repo.Nics(ctx)
	if err != nil {
		return topology.CheckResult{}, fmt.Errorf("读取 nic_info 失败: %w", err)
	}
	gpus, err := s.repo.GpuTopo(ctx)
	if err != nil {
		return topology.CheckResult{}, fmt.Errorf("读取 gpu_topo 失败: %w", err)
	}
	clusterNodes, err := s.repo.ClusterNodes(ctx)
	if err != nil {
		return topology.CheckResult{}, fmt.Errorf("读取 cluster_nodes 失败: %w", err)
	}

	nodeTypes := make(map[string]string)
	for _, n := range nodes {
		name := normalizeName(n.HostName)
		if name == "" {
			continue
		}
		nodeTypes[name] = strings.ToLower(n.Type)
	}

	leafBlocks, leafSet := buildLeafInfo(clusterNodes, nodeTypes)
	macToMlx, nameToMlx := buildMlxMaps(nics)
	gpuMap := buildGpuLegendMap(gpus)

	totalLinks := 0
	var issues []topology.LinkIssue
	badNodes := make(map[string]struct{})
	seenLinks := make(map[string]struct{})

	for _, rec := range lldps {
		leaf := normalizeName(rec.DeviceName)
		server := normalizeName(rec.RemoteSysName)
		if leaf == "" || server == "" {
			continue
		}
		if len(leafSet) > 0 {
			if _, ok := leafSet[leaf]; !ok {
				continue
			}
		} else if nodeTypes[leaf] != "leaf" {
			continue
		}
		if nodeTypes[server] != "server" {
			continue
		}
		if isMgmtPort(rec.RemotePortDesc) {
			continue
		}

		linkKey := fmt.Sprintf("%s|%s|%s|%s", leaf, server, strings.TrimSpace(rec.LocalPortDesc), strings.TrimSpace(rec.RemotePortDesc))
		if _, ok := seenLinks[linkKey]; ok {
			continue
		}
		seenLinks[linkKey] = struct{}{}

		totalLinks++
		serverPort := mapToMlx(macToMlx, nameToMlx, server, rec)

		legendKey := strings.ToLower(serverPort)
		gpuList := gpuMap[server][legendKey]

		var reasonParts []string
		if serverPort == "" {
			reasonParts = append(reasonParts, "未找到 mlx 网卡映射")
		}
		if len(gpuList) == 0 {
			reasonParts = append(reasonParts, "缺少对应 GPU 绑定")
		}

		if len(reasonParts) > 0 {
			badNodes[server] = struct{}{}
			issues = append(issues, topology.LinkIssue{
				Leaf:       leaf,
				Server:     server,
				LeafPort:   rec.LocalPortDesc,
				ServerPort: fallbackPort(serverPort, rec.RemotePortDesc),
				Block:      leafBlocks[leaf],
				Reason:     strings.Join(reasonParts, "; "),
			})
		}
	}

	badList := make([]string, 0, len(badNodes))
	for name := range badNodes {
		badList = append(badList, name)
	}
	sort.Strings(badList)
	sort.Slice(issues, func(i, j int) bool {
		if issues[i].Leaf != issues[j].Leaf {
			return issues[i].Leaf < issues[j].Leaf
		}
		if issues[i].Server != issues[j].Server {
			return issues[i].Server < issues[j].Server
		}
		return issues[i].LeafPort < issues[j].LeafPort
	})

	return topology.CheckResult{
		BadNodes:    badList,
		TotalLinks:  totalLinks,
		BadLinks:    len(issues),
		NormalLinks: totalLinks - len(issues),
		Issues:      issues,
	}, nil
}

func buildLeafInfo(clusterNodes []topologyrepo.ClusterNode, nodeTypes map[string]string) (map[string]string, map[string]struct{}) {
	leafBlocks := make(map[string]string)
	leafSet := make(map[string]struct{})
	for _, n := range clusterNodes {
		name := normalizeName(n.Hostname)
		if name == "" || strings.ToLower(n.Role) != "leaf" {
			continue
		}
		leafSet[name] = struct{}{}
		if n.Block > 0 {
			leafBlocks[name] = fmt.Sprintf("%d", n.Block)
		}
	}
	if len(leafSet) == 0 {
		for name, typ := range nodeTypes {
			if typ == "leaf" {
				leafSet[name] = struct{}{}
			}
		}
	}
	return leafBlocks, leafSet
}

func buildGpuLegendMap(gpus []topologyrepo.GpuLink) map[string]map[string][]string {
	out := make(map[string]map[string][]string)
	for _, g := range gpus {
		host := normalizeName(g.HostName)
		legend := strings.ToLower(strings.TrimSpace(g.Legend))
		toDevDesc := strings.ToLower(strings.TrimSpace(g.ToDevDesc))
		key := toDevDesc
		if key == "" {
			key = legend
		}
		if host == "" || key == "" {
			continue
		}
		if _, ok := out[host]; !ok {
			out[host] = make(map[string][]string)
		}
		out[host][key] = append(out[host][key], g.FromDev)
	}
	return out
}

func normalizeName(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func normalizeMac(mac string) string {
	cleaned := strings.ToLower(strings.TrimSpace(mac))
	cleaned = strings.TrimPrefix(cleaned, "0x")
	cleaned = strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(cleaned, ":", ""), "-", ""), ".", "")
	if cleaned == "" {
		return ""
	}
	if len(cleaned) != 12 {
		return cleaned
	}
	return fmt.Sprintf("%s-%s-%s", cleaned[0:4], cleaned[4:8], cleaned[8:])
}

func nicLookupKey(hostname, mac string) string {
	host := normalizeName(hostname)
	normMac := normalizeMac(mac)
	if host == "" || normMac == "" {
		return ""
	}
	return fmt.Sprintf("%s-%s", host, normMac)
}

func buildMlxMaps(nics []topologyrepo.Nic) (map[string]string, map[string]string) {
	macToMlx := make(map[string]string)
	nameToMlx := make(map[string]string)
	for _, n := range nics {
		host := normalizeName(n.Hostname)
		mlx := strings.ToLower(strings.TrimSpace(n.MlxName))
		if host != "" && mlx != "" {
			nicKey := fmt.Sprintf("%s-%s", host, strings.ToLower(strings.TrimSpace(n.NicName)))
			nameToMlx[nicKey] = n.MlxName
		}
		if key := nicLookupKey(n.Hostname, n.MacAddress); key != "" && mlx != "" {
			macToMlx[key] = n.MlxName
		}
	}
	return macToMlx, nameToMlx
}

func mapToMlx(macToMlx, nameToMlx map[string]string, hostname string, rec topologyrepo.LLDPRecord) string {
	// 优先按 MAC 映射到 mlx 名。
	if key := nicLookupKey(hostname, rec.RemotePortDesc); key != "" {
		if mlx := macToMlx[key]; mlx != "" {
			return mlx
		}
	}
	if key := nicLookupKey(hostname, rec.RemoteManAddr); key != "" {
		if mlx := macToMlx[key]; mlx != "" {
			return mlx
		}
	}
	// 再按接口名（enp*/eno*）映射到 mlx 名。
	host := normalizeName(hostname)
	if host == "" {
		return ""
	}
	ifName := strings.ToLower(strings.TrimSpace(rec.RemotePortDesc))
	if ifName == "" {
		return ""
	}
	return nameToMlx[fmt.Sprintf("%s-%s", host, ifName)]
}

func fallbackPort(port, desc string) string {
	if strings.TrimSpace(port) != "" {
		return port
	}
	return desc
}

func isMgmtPort(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "" {
		return false
	}
	if strings.HasPrefix(n, "eno") || strings.HasPrefix(n, "eth0") || n == "eth0" {
		return true
	}
	return false
}
