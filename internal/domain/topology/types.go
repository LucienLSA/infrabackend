package topology

// CheckResult 表示拓扑检查结果。
type CheckResult struct {
	BadNodes    []string    `json:"bad_nodes"`
	TotalLinks  int         `json:"total_links"`
	BadLinks    int         `json:"bad_links"`
	NormalLinks int         `json:"normal_links"`
	Issues      []LinkIssue `json:"issues,omitempty"`
}

// LinkIssue 记录单条链路的异常原因。
type LinkIssue struct {
	Leaf       string `json:"leaf"`
	Server     string `json:"server"`
	Block      string `json:"block,omitempty"`
	LeafPort   string `json:"leaf_port"`
	ServerPort string `json:"server_port"`
	Reason     string `json:"reason"`
}
