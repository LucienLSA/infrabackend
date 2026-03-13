package cpuserver

import (
	"fmt"
	"strconv"
	"strings"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/ssh"
)

type info struct {
	Status         string
	Name           string
	CPUModel       string
	CPUCores       int
	Memory         string
	OS             string
	Kernel         string
	TotalMemory    string
	DiskCount      int
	Description    string
	CPUUsage       string
	MemoryUsage    string
	DiskUsage      string
	LoadAverage    string
	Uptime         string
	NetworkInfo    string
	ProcessesCount int
	Temperature    string
	PowerStatus    string
	ServicesStatus string
}

type collector struct {
	base config.SSHConfig
}

func newCollector(cfg config.SSHConfig) *collector {
	return &collector{base: cfg}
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
	data.CPUModel = runTrim(client, `lscpu | grep "Model name" | cut -d: -f2 | xargs`)
	if out := runTrim(client, "nproc"); out != "" {
		if cores, err := strconv.Atoi(out); err == nil {
			data.CPUCores = cores
		}
	}
	data.TotalMemory = runTrim(client, `free -h | grep "Mem:" | awk '{print $2}'`)
	data.Memory = data.TotalMemory
	data.OS = runTrim(client, `cat /etc/os-release | grep PRETTY_NAME | cut -d= -f2 | tr -d '"'`)
	data.Kernel = runTrim(client, "uname -r")
	data.Description = fmt.Sprintf("运行 %s", fallback(data.OS, "Unknown OS"))

	data.CPUUsage = addPercent(runTrim(client, `top -bn1 | grep 'Cpu(s)' | awk '{print $2}' | cut -d'%' -f1`))
	data.MemoryUsage = addPercent(runTrim(client, `free | grep Mem | awk '{printf "%.1f", $3/$2 * 100.0}'`))
	data.DiskUsage = addPercent(runTrim(client, `df -h | grep -E '^/dev/' | awk '{sum+=$5} END {print sum}' | sed 's/%//'`))
	data.LoadAverage = runTrim(client, `uptime | awk -F'load average:' '{print $2}' | awk '{print $1}' | sed 's/,//'`)
	data.Uptime = runTrim(client, "uptime -p")
	data.NetworkInfo = runTrim(client, `ip addr show | grep 'inet ' | grep -v '127.0.0.1' | awk '{print $2}' | head -3`)
	data.Temperature = runTrim(client, `sensors 2>/dev/null | grep 'Core 0' | awk '{print $3}' | sed 's/+//' | sed 's/°C//'`)
	if data.Temperature == "" {
		temp := runTrim(client, `cat /sys/class/thermal/thermal_zone*/temp 2>/dev/null | head -1`)
		if temp != "" {
			if val, err := strconv.Atoi(temp); err == nil {
				data.Temperature = fmt.Sprintf("%.1f", float64(val)/1000) + "°C"
			}
		}
	}
	data.PowerStatus = runTrim(client, `cat /sys/class/power_supply/BAT*/status 2>/dev/null || echo 'AC'`)
	data.ServicesStatus = runTrim(client, `systemctl is-active ssh 2>/dev/null || echo 'unknown'`)
	data.ProcessesCount = atoi(runTrim(client, "ps aux | wc -l")) - 1
	data.DiskCount = atoi(runTrim(client, `lsblk | grep disk | wc -l`))

	return data, nil
}

func (c *collector) test(model sshCredential) (bool, string) {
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
		return false, err.Error()
	}
	out, err := client.Run("echo 'SSH connection successful'")
	if err != nil {
		return false, err.Error()
	}
	if strings.TrimSpace(out) == "SSH connection successful" {
		return true, "Connection successful"
	}
	return true, strings.TrimSpace(out)
}

type sshCredential struct {
	IP       string
	Username string
	Password string
	Port     int
}

func runTrim(client *ssh.Client, cmd string) string {
	out, err := client.Run(cmd)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

func atoi(v string) int {
	if v == "" {
		return 0
	}
	i, _ := strconv.Atoi(v)
	return i
}

func addPercent(v string) string {
	if v == "" {
		return ""
	}
	return v + "%"
}

func fallback(values ...string) string {
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}
