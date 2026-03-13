package server

import (
	"fmt"
	"strconv"
	"strings"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/ssh"
)

type info struct {
	Name              string
	Status            string
	StorageType       string
	TotalCapacity     string
	UsedCapacity      string
	AvailableCapacity string
	OS                string
	CPUModel          string
	CPUCores          int
	TotalMemory       string
	CPUUsage          string
	MemoryUsage       string
	Temperature       string
	IOPS              string
	Throughput        string
	Latency           string
	PowerStatus       string
	Description       string
}

type collector struct {
	base config.SSHConfig
}

func newCollector(cfg config.SSHConfig) *collector {
	return &collector{base: cfg}
}

type sshCredential struct {
	IP       string
	Username string
	Password string
	Port     int
}

func (c *collector) collect(model sshCredential) (info, error) {
	cfg := c.base.Resolve(model.IP)
	if model.Username != "" {
		cfg.Username = model.Username
	}
	if model.Password != "" {
		cfg.Password = model.Password
	}
	if model.Port > 0 {
		cfg.Port = model.Port
	}
	client := ssh.NewClient(cfg)
	defer client.Close()
	if err := client.Connect(); err != nil {
		return info{Status: "error", Description: err.Error()}, err
	}

	data := info{Status: "online"}
	data.Name = runTrim(client, "hostname")
	data.OS = parseOS(runTrim(client, `cat /etc/os-release | grep PRETTY_NAME`))
	data.Description = fmt.Sprintf("运行 %s", fallback(data.OS, "Unknown OS"))
	data.CPUModel = runTrim(client, `lscpu | grep "Model name" | cut -d: -f2 | xargs`)
	if out := runTrim(client, "nproc"); out != "" {
		data.CPUCores = atoi(out)
	}
	data.TotalMemory = runTrim(client, `free -h | grep "Mem:" | awk '{print $2}'`)
	data.CPUUsage = addPercent(runTrim(client, `top -bn1 | grep 'Cpu(s)' | awk '{print $2}' | cut -d'%' -f1`))
	data.MemoryUsage = addPercent(runTrim(client, `free | grep Mem | awk '{printf "%.1f", $3/$2 * 100.0}'`))
	data.Temperature = runTrim(client, `sensors 2>/dev/null | grep -m1 'temp' | awk '{print $2}'`)
	data.IOPS = runTrim(client, `iostat -dx 1 1 2>/dev/null | awk 'NR>3 {print $1 ":" $2}' | paste -sd "," -`)
	data.Throughput = runTrim(client, `sar -b 1 1 2>/dev/null | tail -1 | awk '{print $5"MB/s"}'`)
	data.Latency = runTrim(client, `iostat -xd 1 1 2>/dev/null | awk 'NR>3 {print $1 ":" $10"ms"}' | paste -sd "," -`)
	data.PowerStatus = runTrim(client, `cat /sys/class/power_supply/BAT*/status 2>/dev/null || echo 'AC'`)

	return data, nil
}

func runTrim(client *ssh.Client, cmd string) string {
	out, err := client.Run(cmd)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func addPercent(v string) string {
	if v == "" {
		return ""
	}
	return strings.TrimSuffix(v, "%") + "%"
}

func parseOS(raw string) string {
	if raw == "" {
		return ""
	}
	parts := strings.Split(raw, "=")
	if len(parts) == 2 {
		return strings.Trim(parts[1], `"`)
	}
	return raw
}

func atoi(val string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(val))
	return i
}
