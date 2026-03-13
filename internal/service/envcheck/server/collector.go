package server

import (
	"strings"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/ssh"
)

// checkData 表示一次检查采集到的信息。
type checkData struct {
	Status   string
	Name     string
	GPUCount int
	GPUModel string
	CPUInfo  string
	OSDesc   string
	Message  string
}

type checkCollector struct {
	base config.SSHConfig
}

func newCheckCollector(cfg config.SSHConfig) *checkCollector {
	return &checkCollector{base: cfg}
}

func (c *checkCollector) collect(ip string) (checkData, error) {
	cfg := c.base.Resolve(ip)
	client := ssh.NewClient(cfg)
	defer client.Close()

	if err := client.Connect(); err != nil {
		return checkData{Status: "error", Message: err.Error()}, err
	}

	data := checkData{Status: "online"}

	if out, err := client.Run("hostname"); err == nil {
		data.Name = strings.TrimSpace(out)
	}

	if gpuOut, err := client.Run(`nvidia-smi --query-gpu=name --format=csv,noheader`); err == nil {
		lines := strings.Split(strings.TrimSpace(gpuOut), "\n")
		data.GPUCount = len(lines)
		if len(lines) > 0 {
			data.GPUModel = strings.TrimSpace(lines[0])
		}
	}

	if cpuOut, err := client.Run(`lscpu | grep "Model name" | cut -d: -f2 | xargs`); err == nil {
		data.CPUInfo = strings.TrimSpace(cpuOut)
	}

	if osOut, err := client.Run(`cat /etc/os-release | grep PRETTY_NAME | cut -d= -f2 | tr -d '"'`); err == nil {
		data.OSDesc = strings.TrimSpace(osOut)
	}

	return data, nil
}
