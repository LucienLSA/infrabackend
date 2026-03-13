package envcheck

// ExcelData 表示导入的 Excel 数据。
type ExcelData struct {
	TotalCount int              `json:"totalCount"`
	Columns    []string         `json:"columns"`
	Data       []map[string]any `json:"data"`
}

// ProgressMetric 描述单项进度。
type ProgressMetric struct {
	Completed  int     `json:"completed"`
	Total      int     `json:"total"`
	Percentage float64 `json:"percentage"`
}

// DeploymentProgress 汇总各阶段部署进度。
type DeploymentProgress struct {
	RackMounting      ProgressMetric `json:"rackMounting"`
	OSInstallation    ProgressMetric `json:"osInstallation"`
	NetworkRackMount  ProgressMetric `json:"networkRackMounting"`
	SoftwareConfig    ProgressMetric `json:"softwareConfig"`
	SingleNodeTesting ProgressMetric `json:"singleNodeTesting"`
	ClusterTesting    ProgressMetric `json:"clusterTesting"`
}

// UploadSummary 表示文件解析摘要。
type UploadSummary struct {
	RecordCount     int `json:"recordCount"`
	DeviceCount     int `json:"deviceCount"`
	ErrorCount      int `json:"errorCount"`
	ConnectionCount int `json:"connectionCount"`
}

// UploadResponse 表示上传响应。
type UploadResponse struct {
	FileName    string            `json:"fileName"`
	FileSize    int               `json:"fileSize"`
	FileType    string            `json:"fileType"`
	UploadTime  string            `json:"uploadTime"`
	Summary     UploadSummary     `json:"summary"`
	ParseResult ParseResult       `json:"parseResult"`
	SaveResult  ApplyParseSummary `json:"saveResult"`
}
