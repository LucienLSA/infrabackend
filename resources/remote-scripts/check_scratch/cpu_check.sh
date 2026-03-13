#!/bin/bash

# =============================================================================
# 综合CPU检查脚本 - 包含系统信息、硬件配置等全面检查
# =============================================================================

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 获取机器序列号
mac_sn=`dmidecode -t 1 | grep Serial | awk '{print $NF}' 2>/dev/null || echo "Unknown"`
if [ -f "fru.log" ]; then
    mac_sn=`awk '$0 ~ /Product Serial/ {print $NF}' fru.log 2>/dev/null || echo "${mac_sn}"`
fi

# 设置目录
lib_dir=$(cd $(dirname $0);pwd)
tool_dir=${lib_dir}/../tools/
log_dir=${lib_dir}/../log/
conf_dir=${lib_dir}/../conf/

mkdir -p ${tool_dir}
mkdir -p ${log_dir}
mkdir -p ${conf_dir}

# 检查阶段
stress_phase=Precheck
test_name=Comprehensive_CPU_Check

# 检查日志文件
check_log="${test_name}_comprehensive.log"
echo "=== 综合CPU检查报告 ===" > ${check_log}
echo "检查时间: $(date)" >> ${check_log}
echo "机器序列号: ${mac_sn}" >> ${check_log}
echo "" >> ${check_log}

# 检查项函数
check_item() {
    local metric_name="$1"
    local expected_value="$2"
    local actual_value="$3"
    local description="$4"
    
    local result=""
    if [ "${actual_value}" = "${expected_value}" ] || [ "${actual_value}" = "PASS" ] || [ "${expected_value}" = "PASS" ]; then
        result="PASS"
        echo -e "${GREEN}✓${NC} ${description}: ${actual_value}"
    else
        result="FAIL"
        echo -e "${RED}✗${NC} ${description}: ${actual_value} (期望: ${expected_value})"
    fi
    
    echo "${mac_sn},${stress_phase},${test_name},${metric_name},${expected_value},${actual_value},${result},${description}" >> ${check_log}
    echo "" >> ${check_log}
}

# 获取实际值函数
get_os_version() {
    cat /etc/os-release | grep PRETTY_NAME | cut -d'"' -f2 2>/dev/null || echo "Unknown"
}

get_kernel_version() {
    uname -r 2>/dev/null || echo "Unknown"
}

get_system_disk() {
    df -h / | tail -1 | awk '{print $1}' 2>/dev/null || echo "Unknown"
}

get_server_model() {
    dmidecode -t 1 | grep "Product Name:" | cut -d':' -f2 | xargs 2>/dev/null || echo "Unknown"
}

get_cpu_model() {
    lscpu | grep "Model name:" | cut -d':' -f2 | xargs 2>/dev/null || echo "Unknown"
}

get_cpu_count() {
    lscpu | grep "^CPU(s):" | awk '{print $2}' 2>/dev/null || echo "Unknown"
}

get_memory_info() {
    # 获取内存型号和容量（以第一个内存条为例）
    dmidecode -t memory | grep -A5 "Memory Device" | grep "Size:" | head -1 | cut -d':' -f2 | xargs 2>/dev/null || echo "Unknown"
}

get_memory_count() {
    dmidecode -t memory | grep -c "Memory Device" 2>/dev/null || echo "Unknown"
}

get_total_memory() {
    free -h | grep "Mem:" | awk '{print $2}' 2>/dev/null || echo "Unknown"
}

get_disk_count() {
    lsblk -d -o NAME,TYPE | grep disk | wc -l 2>/dev/null || echo "Unknown"
}

get_disk_info() {
    # 获取硬盘规格信息
    lsblk -d -o NAME,SIZE,MODEL | grep -v "NAME" | head -5 2>/dev/null || echo "Unknown"
}

get_nic_count() {
    lspci | grep -i ethernet | wc -l 2>/dev/null || echo "Unknown"
}

get_nic_info() {
    # 获取网卡型号信息
    lspci | grep -i ethernet | head -3 2>/dev/null || echo "Unknown"
}

get_nic_firmware() {
    # 获取第一个网卡的固件版本
    local first_nic=$(ip link show | grep -E "^[0-9]+:" | grep -v lo | head -1 | cut -d':' -f2 | xargs 2>/dev/null)
    if [ -n "$first_nic" ]; then
        ethtool -i $first_nic 2>/dev/null | grep "firmware-version:" | cut -d':' -f2 | xargs || echo "Unknown"
    else
        echo "Unknown"
    fi
}

get_nic_driver() {
    # 获取第一个网卡的驱动版本
    local first_nic=$(ip link show | grep -E "^[0-9]+:" | grep -v lo | head -1 | cut -d':' -f2 | xargs 2>/dev/null)
    if [ -n "$first_nic" ]; then
        ethtool -i $first_nic 2>/dev/null | grep "driver:" | cut -d':' -f2 | xargs || echo "Unknown"
    else
        echo "Unknown"
    fi
}

# =============================================================================
# 1. 系统软件信息检查
# =============================================================================
echo -e "${BLUE}=== 1. 系统软件信息检查 ===${NC}"

os_version=$(get_os_version)
check_item "OS_Version" "Ubuntu 22.04 LTS" "${os_version}" "操作系统版本"

kernel_version=$(get_kernel_version)
check_item "Kernel_Version" "5.15.0-89-generic" "${kernel_version}" "内核版本"

system_disk=$(get_system_disk)
check_item "System_Disk" "nvme1n1p4" "${system_disk}" "系统盘安装位置"

# =============================================================================
# 2. 服务器硬件信息检查
# =============================================================================
echo -e "${BLUE}=== 2. 服务器硬件信息检查 ===${NC}"

server_model=$(get_server_model)
check_item "Server_Model" "G893-SD1-AAX3-MD0" "${server_model}" "服务器型号"

# =============================================================================
# 3. CPU信息检查
# =============================================================================
echo -e "${BLUE}=== 3. CPU信息检查 ===${NC}"

cpu_model=$(get_cpu_model)
check_item "CPU_Model" "Intel(R) Xeon(R) Platinum 8558" "${cpu_model}" "CPU型号"

cpu_count=$(get_cpu_count)
check_item "CPU_Count" "192" "${cpu_count}" "CPU核心数量"

# CPU最大频率
cpu_max_freq=$(lscpu | grep "CPU max MHz:" | awk '{print $4}' 2>/dev/null || echo "Unknown")
check_item "CPU_Max_Freq" "4000" "${cpu_max_freq}" "CPU最大频率(MHz)"

# NUMA节点
numa_nodes=$(lscpu | grep "NUMA node(s):" | awk '{print $3}' 2>/dev/null || echo "Unknown")
check_item "NUMA_Nodes" "2" "${numa_nodes}" "NUMA节点数量"

# =============================================================================
# 4. 内存信息检查
# =============================================================================
echo -e "${BLUE}=== 4. 内存信息检查 ===${NC}"

memory_info=$(get_memory_info)
check_item "Memory_Model" "64 GB" "${memory_info}" "内存型号及容量"

memory_count=$(get_memory_count)
check_item "Memory_Count" "32" "${memory_count}" "内存条数量"

total_memory=$(get_total_memory)
check_item "Total_Memory" "2.0Ti" "${total_memory}" "总内存容量"

# =============================================================================
# 5. 硬盘信息检查
# =============================================================================
echo -e "${BLUE}=== 5. 硬盘信息检查 ===${NC}"

disk_count=$(get_disk_count)
check_item "Disk_Count" "5" "${disk_count}" "硬盘数量"

# 硬盘规格信息
disk_info=$(get_disk_info)
echo -e "${YELLOW}硬盘规格详情:${NC}"
echo "${disk_info}"

# 统计不同规格硬盘数量
nvme_3_84t_count=$(lsblk -d -o NAME,SIZE,MODEL | grep "3.5T" | wc -l 2>/dev/null || echo "0")
check_item "NVME_3.84T_Count" "4" "${nvme_3_84t_count}" "3.84TB NVMe硬盘数量"

nvme_960g_count=$(lsblk -d -o NAME,SIZE,MODEL | grep "894.3G" | wc -l 2>/dev/null || echo "0")
check_item "NVME_960G_Count" "1" "${nvme_960g_count}" "960GB NVMe硬盘数量"

# =============================================================================
# 6. 网卡信息检查
# =============================================================================
echo -e "${BLUE}=== 6. 网卡信息检查 ===${NC}"

nic_count=$(get_nic_count)
check_item "NIC_Count" "10" "${nic_count}" "网卡数量"

# 网卡型号信息
nic_info=$(get_nic_info)
echo -e "${YELLOW}网卡型号详情:${NC}"
echo "${nic_info}"

# 网卡固件版本
nic_firmware=$(get_nic_firmware)
check_item "NIC_Firmware" "PASS" "${nic_firmware}" "网卡固件版本"

# 网卡驱动版本
nic_driver=$(get_nic_driver)
check_item "NIC_Driver" "mlx5_core" "${nic_driver}" "网卡驱动版本"

# =============================================================================
# 7. 详细硬件信息输出
# =============================================================================
echo -e "${BLUE}=== 7. 详细硬件信息 ===${NC}"

echo -e "${YELLOW}CPU详细信息:${NC}"
lscpu | grep -E "(Model name|CPU\(s\)|Thread|Socket|NUMA|Cache)"

echo -e "${YELLOW}内存详细信息:${NC}"
dmidecode -t memory | grep -E "(Size|Type|Speed|Manufacturer|Part Number)" | head -10

echo -e "${YELLOW}硬盘详细信息:${NC}"
lsblk -d -o NAME,SIZE,MODEL,TYPE

echo -e "${YELLOW}网卡详细信息:${NC}"
lspci | grep -i ethernet

# =============================================================================
# 8. 检查结果汇总
# =============================================================================
echo -e "${BLUE}=== 8. 检查结果汇总 ===${NC}"

# 统计PASS/FAIL数量
pass_count=$(grep -c "PASS" ${check_log} 2>/dev/null || echo "0")
fail_count=$(grep -c "FAIL" ${check_log} 2>/dev/null || echo "0")
total_count=$((pass_count + fail_count))

echo -e "${GREEN}通过项目: ${pass_count}${NC}"
echo -e "${RED}失败项目: ${fail_count}${NC}"
echo -e "${BLUE}总检查项目: ${total_count}${NC}"

if [ ${fail_count} -eq 0 ]; then
    echo -e "${GREEN}✓ 所有检查项目通过！${NC}"
    overall_result="PASS"
else
    echo -e "${RED}✗ 发现 ${fail_count} 个检查项目失败！${NC}"
    overall_result="FAIL"
fi

echo "" >> ${check_log}
echo "=== 检查结果汇总 ===" >> ${check_log}
echo "通过项目: ${pass_count}" >> ${check_log}
echo "失败项目: ${fail_count}" >> ${check_log}
echo "总检查项目: ${total_count}" >> ${check_log}
echo "整体结果: ${overall_result}" >> ${check_log}

echo ""
echo -e "${BLUE}详细检查报告已保存到: ${check_log}${NC}"
