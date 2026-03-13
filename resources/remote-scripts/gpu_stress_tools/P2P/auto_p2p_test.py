#!/usr/bin/env python3
"""
自动化P2P测试脚本
运行GPU P2P带宽测试
"""

import os
import sys
import subprocess
import time
from datetime import datetime

def get_machine_info():
    """获取当前机器信息"""
    try:
        # 获取IP地址
        result = subprocess.run(['ip', 'a', 's', 'bond0'], capture_output=True, text=True)
        if result.returncode == 0:
            ip = subprocess.run(['awk', '$1 == "inet" {print $2}'], input=result.stdout, 
                              capture_output=True, text=True).stdout.strip()
            ip = subprocess.run(['awk', '-F/', '{print $1}'], input=ip, 
                              capture_output=True, text=True).stdout.strip()
        else:
            # 备用方法获取IP
            ip = subprocess.run(['hostname', '-I'], capture_output=True, text=True).stdout.strip().split()[0]
    except:
        ip = "127.0.0.1"
    
    try:
        # 获取序列号
        result = subprocess.run(['ipmitool', 'fru', 'list', '0'], capture_output=True, text=True)
        if result.returncode == 0:
            sn = subprocess.run(['awk', '$0 ~ /Product Serial/ {print $NF}'], 
                              input=result.stdout, capture_output=True, text=True).stdout.strip()
        else:
            sn = f"AUTO_{int(time.time())}"
    except:
        sn = f"AUTO_{int(time.time())}"
    
    return ip, sn

def check_gpu_count():
    """检查GPU数量"""
    try:
        result = subprocess.run(['nvidia-smi', '--list-gpus'], capture_output=True, text=True)
        if result.returncode == 0:
            gpu_count = len([line for line in result.stdout.split('\n') if 'GPU' in line])
            print(f"检测到 {gpu_count} 块GPU")
            return gpu_count
        else:
            print("❌ 无法检测GPU")
            return 0
    except:
        print("❌ nvidia-smi命令不可用")
        return 0

def check_p2p_tool():
    """检查P2P测试工具"""
    tool_path = "p2pBandwidthLatencyTest"
    if os.path.exists(tool_path):
        print(f"✅ 找到P2P测试工具: {tool_path}")
        return True
    else:
        print(f"❌ P2P测试工具不存在: {tool_path}")
        return False

def run_p2p_test():
    """运行P2P测试"""
    print("\n=== 开始运行P2P测试 ===")
    
    # 确保日志目录存在
    os.makedirs("logs", exist_ok=True)
    
    # 检查P2P工具
    if not check_p2p_tool():
        return False
    
    # 检查GPU数量
    gpu_count = check_gpu_count()
    if gpu_count < 2:
        print("❌ P2P测试需要至少2块GPU")
        return False
    
    # 运行P2P测试
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    log_file = f"logs/p2p_test_{timestamp}.log"
    
    print("开始运行P2P带宽测试...")
    
    try:
        # 设置工具权限
        subprocess.run(['chmod', '+x', 'p2pBandwidthLatencyTest'], capture_output=True)
        
        # 运行P2P测试
        cmd = ["./p2pBandwidthLatencyTest", "--numElems=10474830000"]
        
        with open(log_file, 'w') as f:
            f.write(f"=== P2P带宽测试 ===\n")
            f.write(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"GPU数量: {gpu_count}\n")
            f.write(f"执行命令: {' '.join(cmd)}\n\n")
            
            result = subprocess.run(cmd, stdout=f, stderr=subprocess.STDOUT, text=True, timeout=300)
            
            f.write(f"\n=== 测试结束 ===\n")
            f.write(f"结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"返回码: {result.returncode}\n")
        
        if result.returncode != 0:
            print(f"❌ P2P测试失败 (返回码: {result.returncode})")
            return False
        
        # 解析测试结果
        results = parse_p2p_results(log_file)
        
        # 检查结果
        success = check_p2p_results(results)
        
        # 记录检查结果
        record_p2p_results(results, timestamp)
        
        print(f"测试结果保存在: {log_file}")
        return success
        
    except subprocess.TimeoutExpired:
        print("❌ P2P测试超时")
        return False
    except Exception as e:
        print(f"❌ 运行P2P测试时出错: {e}")
        return False

def parse_p2p_results(log_file):
    """解析P2P测试结果"""
    results = {
        "uni_p2p_disable": None,
        "uni_p2p_enable": None,
        "bi_p2p_disable": None,
        "bi_p2p_enable": None
    }
    
    try:
        with open(log_file, 'r') as f:
            content = f.read()
            lines = content.split('\n')
            
            flag_index = None
            for line in lines:
                line = line.strip()
                if not line:
                    continue
                
                parts = line.split()
                if len(parts) < 2:
                    continue
                
                # 检测测试类型
                if "Unidirectional P2P=Disabled" in line:
                    flag_index = 'uni_p2p_disable'
                    continue
                elif "Unidirectional P2P=Enabled" in line:
                    flag_index = 'uni_p2p_enable'
                    continue
                elif "Bidirectional P2P=Disabled" in line:
                    flag_index = 'bi_p2p_disable'
                    continue
                elif "Bidirectional P2P=Enabled" in line:
                    flag_index = 'bi_p2p_enable'
                    continue
                
                # 解析数值
                if flag_index and parts[0].isdigit():
                    try:
                        values = [float(x) for x in parts[1:]]
                        if values:
                            min_value = min(values)
                            if results[flag_index] is None or results[flag_index] > min_value:
                                results[flag_index] = min_value
                    except ValueError:
                        continue
    
    except Exception as e:
        print(f"解析结果时出错: {e}")
    
    return results

def check_p2p_results(results):
    """检查P2P测试结果"""
    baselines = {
        "uni_p2p_enable": 360,
        "bi_p2p_enable": 760
    }
    
    success = True
    print("\n=== P2P测试结果 ===")
    
    for key, baseline in baselines.items():
        value = results.get(key)
        if value is None:
            print(f"❌ {key}: 未获取到结果")
            success = False
        elif value >= baseline:
            print(f"✅ {key}: {value:.1f} GB/s (基准: {baseline} GB/s)")
        else:
            print(f"❌ {key}: {value:.1f} GB/s < {baseline} GB/s (基准)")
            success = False
    
    return success

def record_p2p_results(results, timestamp):
    """记录P2P测试结果"""
    check_log = f"logs/p2p_check_{timestamp}.log"
    
    # 获取机器信息
    ip, sn = get_machine_info()
    
    # 记录结果
    with open(check_log, 'w') as f:
        f.write(f"# P2P测试结果记录\n")
        f.write(f"# 时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
        f.write(f"# 机器: IP={ip}, SN={sn}\n\n")
        
        for key, value in results.items():
            if value is not None:
                f.write(f"{key}: {value:.1f} GB/s\n")
            else:
                f.write(f"{key}: N/A\n")
    
    print(f"结果记录保存在: {check_log}")

def main():
    """主函数"""
    print("=== 自动化P2P测试启动 ===")
    print(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    
    # 进入脚本所在目录
    script_dir = os.path.dirname(os.path.abspath(__file__))
    os.chdir(script_dir)
    print(f"工作目录: {os.getcwd()}")
    
    # 获取机器信息
    ip, sn = get_machine_info()
    print(f"检测到机器信息: IP={ip}, SN={sn}")
    
    # 运行P2P测试
    success = run_p2p_test()
    
    # 输出测试结果
    print("\n=== 测试总结 ===")
    if success:
        print("✅ P2P测试成功")
    else:
        print("❌ P2P测试失败")
    
    print(f"\n结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=== 自动化P2P测试完成 ===")

if __name__ == "__main__":
    main()
