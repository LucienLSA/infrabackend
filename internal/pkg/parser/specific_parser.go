package parser

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// Result 表示解析结果。
type Result struct {
	DeviceInfo  []map[string]string
	Connections map[string][]map[string]string
	Devices     []map[string]string
}

// Summary 表示解析概要。
type Summary struct {
	RecordCount     int
	DeviceCount     int
	ConnectionCount int
	ErrorCount      int
}

// SpecificTableParser 负责 Excel/LLD 文件解析。
type SpecificTableParser struct {
	fileName string
	ext      string
	content  []byte
}

// NewSpecificTableParser 创建解析器。
func NewSpecificTableParser(fileName string, content []byte) *SpecificTableParser {
	return &SpecificTableParser{
		fileName: fileName,
		ext:      strings.ToLower(filepath.Ext(fileName)),
		content:  content,
	}
}

// Parse 返回解析结果与摘要。
func (p *SpecificTableParser) Parse() (Result, Summary, error) {
	switch p.ext {
	case ".xlsx":
		return p.parseExcel()
	case ".lld", ".txt", ".conf", ".cfg":
		return p.parseLLD()
	default:
		return Result{}, Summary{}, fmt.Errorf("不支持的文件类型: %s", p.ext)
	}
}

func (p *SpecificTableParser) parseExcel() (Result, Summary, error) {
	reader := bytes.NewReader(p.content)
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return Result{}, Summary{}, err
	}
	defer func() {
		_ = f.Close()
	}()

	tableMapping := map[string]int{
		"device_info":         7,
		"connection_compute":  10,
		"connection_storage":  11,
		"connection_business": 12,
	}

	deviceInfo := make([]map[string]string, 0)
	connections := map[string][]map[string]string{
		"connection_compute":  {},
		"connection_storage":  {},
		"connection_business": {},
	}

	for table, idx := range tableMapping {
		sheetName, err := sheetNameByIndex(f, idx)
		if err != nil {
			continue
		}
		rows, err := f.GetRows(sheetName)
		if err != nil || len(rows) < 2 {
			continue
		}
		headers := trimHeaders(rows[0])
		data := parseRows(headers, rows[1:])
		if table == "device_info" {
			deviceInfo = data
		} else {
			connections[table] = data
		}
	}

	summary := Summary{
		RecordCount:     len(deviceInfo),
		DeviceCount:     len(deviceInfo),
		ConnectionCount: len(connections["connection_compute"]) + len(connections["connection_storage"]) + len(connections["connection_business"]),
	}

	return Result{
		DeviceInfo:  deviceInfo,
		Connections: connections,
	}, summary, nil
}

func sheetNameByIndex(f *excelize.File, idx int) (string, error) {
	sheets := f.GetSheetList()
	if idx < 0 || idx >= len(sheets) {
		return "", fmt.Errorf("sheet index %d 超界", idx)
	}
	return sheets[idx], nil
}

func trimHeaders(headers []string) []string {
	result := make([]string, len(headers))
	for i, h := range headers {
		result[i] = strings.TrimSpace(h)
	}
	return result
}

func parseRows(headers []string, rows [][]string) []map[string]string {
	data := make([]map[string]string, 0, len(rows))
	for _, row := range rows {
		record := map[string]string{}
		for idx, header := range headers {
			if header == "" {
				continue
			}
			val := ""
			if idx < len(row) {
				val = strings.TrimSpace(row[idx])
			}
			record[header] = val
		}
		if len(record) > 0 {
			data = append(data, record)
		}
	}
	return data
}

func (p *SpecificTableParser) parseLLD() (Result, Summary, error) {
	text := string(p.content)
	lines := strings.Split(text, "\n")
	devices := make([]map[string]string, 0)
	connections := make([]map[string]string, 0)

	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "//") {
			continue
		}
		if strings.Contains(line, "->") {
			conn := parseConnectionLine(line)
			if len(conn) > 0 {
				connections = append(connections, conn)
			}
			continue
		}
		device := parseDeviceLine(line)
		if len(device) > 0 {
			devices = append(devices, device)
		}
	}

	summary := Summary{
		RecordCount:     len(devices),
		DeviceCount:     len(devices),
		ConnectionCount: len(connections),
	}

	return Result{
		Devices: devices,
		Connections: map[string][]map[string]string{
			"lld": connections,
		},
	}, summary, nil
}

func parseDeviceLine(line string) map[string]string {
	record := map[string]string{}
	if strings.Contains(line, "=") {
		parts := strings.Fields(line)
		for _, part := range parts {
			pair := strings.SplitN(part, "=", 2)
			if len(pair) != 2 {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(pair[0]))
			val := strings.TrimSpace(pair[1])
			switch key {
			case "hostname", "device", "name":
				record["name"] = val
			case "ip":
				record["ip"] = val
			case "type":
				record["type"] = val
			case "username":
				record["username"] = val
			case "password":
				record["password"] = val
			case "port":
				record["port"] = val
			case "location":
				record["location"] = val
			case "status":
				record["status"] = val
			}
		}
	} else {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			record["ip"] = fields[0]
			record["name"] = fields[1]
		}
		if len(fields) >= 3 {
			record["type"] = fields[2]
		}
	}
	if record["type"] == "" {
		record["type"] = "server"
	}
	if record["name"] == "" && record["ip"] == "" {
		return nil
	}
	return record
}

func parseConnectionLine(line string) map[string]string {
	parts := strings.Split(line, "->")
	if len(parts) != 2 {
		return nil
	}
	left := strings.TrimSpace(parts[0])
	right := strings.TrimSpace(parts[1])
	if left == "" || right == "" {
		return nil
	}
	return map[string]string{
		"source": left,
		"target": right,
	}
}
