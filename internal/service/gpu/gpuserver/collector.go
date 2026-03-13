package gpuserver

import (
	"fmt"
	"strconv"
	"strings"

	"aidoc-backend/internal/pkg/config"
	"aidoc-backend/internal/pkg/ssh"
)

// serverInfo 表示刷新流程采集到的数据。
type serverInfo struct {
	Status      string
	Name        string
	GPUCount    int
	GPUModel    string
	Memory      string
	CPUInfo     string
	CPUCores    int
	OS          string
	Kernel      string
	Description string
}

type collector struct {
	base config.SSHConfig
}

func newCollector(cfg config.SSHConfig) *collector {
	return &collector{base: cfg}
}

func (c *collector) collect(ip, username, password string) (serverInfo, error) {
	cfg := c.base.Resolve(ip)
	// 如果提供了 username 和 password，则使用传入的值覆盖配置中的值
	if username != "" {
		cfg.Username = username
	}
	if password != "" {
		cfg.Password = password
	}
	client := ssh.NewClient(cfg)
	defer client.Close()

	if err := client.Connect(); err != nil {
		return serverInfo{Status: "error", Description: err.Error()}, err
	}

	info := serverInfo{Status: "online"}

	if out, err := client.Run("hostname"); err == nil {
		info.Name = strings.TrimSpace(out)
	}

	// 先检查 NVIDIA GPU 信息
	nvidiaFound := c.collectNvidiaInfo(client, &info)

	// 如果没有找到 NVIDIA GPU 信息，检查华为 NPU 信息
	if !nvidiaFound {
		c.collectHuaweiNPUInfo(client, &info)
	}

	if cpuOut, err := client.Run(`lscpu | grep "Model name" | cut -d: -f2 | xargs`); err == nil {
		info.CPUInfo = strings.TrimSpace(cpuOut)
	}

	// 获取 CPU 核心数
	if cpuCoresOut, err := client.Run(`cat /proc/cpuinfo | grep "processor" | wc -l`); err == nil {
		cpuCores := strings.TrimSpace(cpuCoresOut)
		if cores, err := strconv.Atoi(cpuCores); err == nil {
			info.CPUCores = cores
		}
	}

	// 获取操作系统信息
	if osOut, err := client.Run(`cat /etc/issue | head -1 | xargs`); err == nil {
		osStr := strings.TrimSpace(osOut)
		// 移除转义字符 \n 和 \l
		osStr = strings.ReplaceAll(osStr, "\\n", "")
		osStr = strings.ReplaceAll(osStr, "\\l", "")
		// 移除可能出现的实际字符串 "n l"
		osStr = strings.ReplaceAll(osStr, "n l", "")
		osStr = strings.TrimSpace(osStr)
		info.OS = osStr
	}

	// 获取内核版本
	if kernelOut, err := client.Run(`uname -r`); err == nil {
		info.Kernel = strings.TrimSpace(kernelOut)
	}

	if desc, err := client.Run(`cat /etc/os-release | grep PRETTY_NAME | cut -d= -f2 | tr -d '"'`); err == nil {
		info.Description = "运行 " + strings.TrimSpace(desc)
	}

	return info, nil
}

// collectNvidiaInfo 收集 NVIDIA GPU 信息
func (c *collector) collectNvidiaInfo(client *ssh.Client, info *serverInfo) bool {
	if gpuOut, err := client.Run(`nvidia-smi --query-gpu=name,memory.total --format=csv,noheader,nounits`); err == nil {
		lines := strings.Split(strings.TrimSpace(gpuOut), "\n")
		info.GPUCount = len(lines)
		if len(lines) > 0 {
			parts := strings.Split(lines[0], ",")
			if len(parts) >= 1 {
				info.GPUModel = "NVIDIA " + strings.TrimSpace(parts[0])
			}
			if len(parts) >= 2 {
				mem := strings.TrimSpace(parts[1])
				if val, convErr := strconv.Atoi(mem); convErr == nil && info.GPUCount > 0 {
					total := val * info.GPUCount
					info.Memory = fmt.Sprintf("%dMB", total)
				} else {
					info.Memory = mem + "MB"
				}
			}
		}
		return true
	}
	return false
}

// collectHuaweiNPUInfo 收集华为 NPU 信息
func (c *collector) collectHuaweiNPUInfo(client *ssh.Client, info *serverInfo) bool {
	// 尝试使用华为 NPU 相关命令获取信息
	if out, err := client.Run(`npu-smi info 2>/dev/null || hccn_tool -i 0 -g 2>/dev/null`); err == nil {
		output := strings.TrimSpace(out)
		if output != "" {
			// 解析华为 NPU 信息
			info.GPUModel = "Huawei NPU 910B4-1"
			info.GPUCount = 0
			info.Memory = "Unknown"

			// 计算 NPU 数量并提取内存信息
			lines := strings.Split(output, "\n")
			memoryPerNPU := 65536 // 每个 NPU 的 HBM 内存总量（MB）
			for _, line := range lines {
				line = strings.TrimSpace(line)
				// 统计 NPU 数量（查找包含 "910B4-1" 和 "OK" 的行）
				if strings.Contains(line, "910B4-1") && strings.Contains(line, "OK") {
					info.GPUCount++
				}
			}

			// 计算总内存
			if info.GPUCount > 0 {
				totalMemory := memoryPerNPU * info.GPUCount
				info.Memory = fmt.Sprintf("%dMB", totalMemory)
			}

			return true
		}
	}
	return false
}

type detailInfo struct {
	GPUUsage       string
	MemoryUsage    string
	Temperature    string
	PowerUsage     string
	FanSpeed       string
	DriverVersion  string
	CUDAVersion    string
	Uptime         string
	ProcessesCount int
}

func (c *collector) collectDetails(ip, username, password string) (detailInfo, error) {
	cfg := c.base.Resolve(ip)
	// 如果提供了 username 和 password，则使用传入的值覆盖配置中的值
	if username != "" {
		cfg.Username = username
	}
	if password != "" {
		cfg.Password = password
	}
	client := ssh.NewClient(cfg)
	defer client.Close()

	if err := client.Connect(); err != nil {
		return detailInfo{}, err
	}

	var det detailInfo

	// 先检查 NVIDIA GPU 详细信息
	nvidiaFound := c.collectNvidiaDetails(client, &det)

	// 如果没有找到 NVIDIA GPU 信息，检查华为 NPU 详细信息
	if !nvidiaFound {
		c.collectHuaweiNPUDetails(client, &det)
	}

	// 获取通用系统信息
	if out, err := client.Run(`uptime -p`); err == nil {
		det.Uptime = strings.TrimSpace(out)
	}

	if out, err := client.Run(`ps aux | wc -l`); err == nil {
		out = strings.TrimSpace(out)
		if n, e := strconv.Atoi(out); e == nil {
			if n > 0 {
				det.ProcessesCount = n - 1
			} else {
				det.ProcessesCount = 0
			}
		}
	}

	return det, nil
}

// collectNvidiaDetails 收集 NVIDIA GPU 详细信息
func (c *collector) collectNvidiaDetails(client *ssh.Client, det *detailInfo) bool {
	if out, err := client.Run(`nvidia-smi --query-gpu=name,utilization.gpu,temperature.gpu,memory.used,memory.total,power.draw,power.limit,utilization.memory,driver_version --format=csv,noheader,nounits | head -1`); err == nil {
		parts := strings.Split(strings.TrimSpace(out), ",")
		if len(parts) >= 9 {
			det.GPUUsage = strings.TrimSpace(parts[1]) + "%"
			det.Temperature = strings.TrimSpace(parts[2]) + "°C"
			used := strings.TrimSpace(parts[3])
			total := strings.TrimSpace(parts[4])
			if u, ue := strconv.Atoi(used); ue == nil {
				if t, te := strconv.Atoi(total); te == nil && t > 0 {
					ug := float64(u) / 1024.0
					tg := float64(t) / 1024.0
					det.MemoryUsage = fmt.Sprintf("%.1f%%", (ug/tg)*100)
				}
			}
			det.PowerUsage = strings.TrimSpace(parts[5]) + "W/" + strings.TrimSpace(parts[6]) + "W"
			det.DriverVersion = strings.TrimSpace(parts[8])
		}
	}

	if out, err := client.Run(`nvidia-smi | head -1`); err == nil {
		line := strings.TrimSpace(out)
		if idx := strings.Index(line, "CUDA Version:"); idx >= 0 {
			s := line[idx+len("CUDA Version:"):]
			det.CUDAVersion = strings.TrimSpace(s)
		}
	}

	// 检查是否获取到了 NVIDIA 相关信息
	return det.GPUUsage != "" || det.DriverVersion != ""
}

// collectHuaweiNPUDetails 收集华为 NPU 详细信息
func (c *collector) collectHuaweiNPUDetails(client *ssh.Client, det *detailInfo) bool {
	// 尝试使用华为 NPU 相关命令获取信息
	if out, err := client.Run(`npu-smi info 2>/dev/null || hccn_tool -i 0 -g 2>/dev/null`); err == nil {
		output := strings.TrimSpace(out)
		if output != "" {
			// 解析 npu-smi info 输出
			lines := strings.Split(output, "\n")
			totalUsage := 0
			totalTemp := 0
			totalPower := 0.0
			npuCount := 0
			totalHBMUsed := 0
			memoryPerNPU := 65536 // 每个 NPU 的 HBM 内存总量（MB）

			// 提取详细信息
			for i, line := range lines {
				line = strings.TrimSpace(line)
				// 提取 NPU 信息行
				if strings.Contains(line, "910B4-1") && strings.Contains(line, "OK") {
					npuCount++
					// 提取温度和功耗
					// 使用字符串分割而不是 Fields，因为输出格式是固定的
					// 示例行: | 0     910B4-1             | OK            | 101.9       38                0    / 0             |
					// 分割符是 |
					parts := strings.Split(line, "|")
					if len(parts) >= 5 {
						// 提取功耗 (Power(W)) 和温度 (Temp(C))
						powerStr := strings.TrimSpace(parts[3])
						powerParts := strings.Fields(powerStr)
						if len(powerParts) >= 2 {
							// 提取功耗 (Power(W))
							if power, err := strconv.ParseFloat(powerParts[0], 64); err == nil {
								totalPower += power
							}
							// 提取温度 (Temp(C))
							if temp, err := strconv.Atoi(powerParts[1]); err == nil {
								totalTemp += temp
							}
						}
					}
					// 下一行包含详细信息
					if i+1 < len(lines) {
						detailLine := strings.TrimSpace(lines[i+1])
						// 提取 AICore 使用率和内存使用情况
						// 示例行: | 0                         | 0000:C1:00.0  | 0           0    / 0          3380 / 65536         |
						detailParts := strings.Split(detailLine, "|")
						if len(detailParts) >= 5 {
							// 提取 AICore 使用率和 HBM 内存使用情况
							// 示例行: | 0                         | 0000:C1:00.0  | 0           0    / 0          3380 / 65536         |
							infoStr := strings.TrimSpace(detailParts[3])
							infoParts := strings.Fields(infoStr)
							if len(infoParts) >= 1 {
								// 提取 AICore 使用率
								if usage, err := strconv.Atoi(infoParts[0]); err == nil {
									totalUsage += usage
								}
							}
							// 提取 HBM 内存使用情况
							hbmStr := strings.TrimSpace(detailParts[4])
							hbmParts := strings.Fields(hbmStr)
							if len(hbmParts) >= 3 {
								if used, err := strconv.Atoi(hbmParts[0]); err == nil {
									totalHBMUsed += used
								}
							}
						}
					}
				}
				// 提取驱动版本
				if strings.Contains(line, "npu-smi") && strings.Contains(line, "Version:") {
					parts := strings.Split(line, "Version:")
					if len(parts) >= 2 {
						version := strings.TrimSpace(parts[1])
						// 移除可能的管道符和多余空格
						version = strings.TrimRight(version, " |")
						// 进一步清理版本号，移除所有空格
						version = strings.ReplaceAll(version, " ", "")
						det.DriverVersion = version
						det.CUDAVersion = version // 华为 NPU 使用自己的版本号
					}
				}
			}

			// 计算平均值
			if npuCount > 0 {
				averageUsage := totalUsage / npuCount
				averageTemp := totalTemp / npuCount
				averagePower := totalPower / float64(npuCount)

				det.GPUUsage = fmt.Sprintf("%d%%", averageUsage)
				det.Temperature = fmt.Sprintf("%d°C", averageTemp)
				det.PowerUsage = fmt.Sprintf("%.1fW", averagePower)
			}

			// 计算 HBM 内存使用率
			if npuCount > 0 {
				totalHBM := memoryPerNPU * npuCount
				usagePercent := (float64(totalHBMUsed) / float64(totalHBM)) * 100
				det.MemoryUsage = fmt.Sprintf("%.1f%%", usagePercent)
			}

			return true
		}
	}

	// 尝试获取详细的 NPU 板卡信息
	if out, err := client.Run(`npu-smi info -t board -i 0 2>/dev/null`); err == nil {
		output := strings.TrimSpace(out)
		if output != "" {
			// 解析 npu-smi info -t board 输出
			lines := strings.Split(output, "\n")
			for _, line := range lines {
				line = strings.TrimSpace(line)
				// 提取软件版本（驱动版本）
				if strings.Contains(line, "Software Version") {
					parts := strings.SplitN(line, " : ", 2)
					if len(parts) >= 2 {
						version := strings.TrimSpace(parts[1])
						det.DriverVersion = version
						det.CUDAVersion = version // 华为 NPU 使用自己的版本号
					}
				}
			}
			return true
		}
	}

	return det.GPUUsage != "" || det.DriverVersion != ""
}
