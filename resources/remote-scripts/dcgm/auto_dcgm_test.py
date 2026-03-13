#!/usr/bin/env python3
"""
自动化DCGM测试脚本
自动检测机器信息，更新机器列表，并运行DCGM测试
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

def update_machine_list(ip, sn, machine_list_file="stress_machine.list"):
    """更新机器列表文件"""
    print(f"检测到机器信息: IP={ip}, SN={sn}")
    
    # 如果文件不存在，创建它
    if not os.path.exists(machine_list_file):
        with open(machine_list_file, 'w') as f:
            f.write(f"{ip}\t{sn}\ttest\t{ip}\n")
        print(f"创建了新的机器列表文件: {machine_list_file}")
        return True
    
    # 检查机器是否已在列表中
    with open(machine_list_file, 'r') as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            parts = line.split()
            if len(parts) >= 2 and (parts[0] == ip or parts[1] == sn):
                print("机器已在列表中")
                return True
    
    # 添加机器到列表
    with open(machine_list_file, 'a') as f:
        f.write(f"{ip}\t{sn}\ttest\t{ip}\n")
    print(f"已将机器添加到列表: {machine_list_file}")
    return True

def run_dcgm_test(test_name, job_id="123456"):
    """运行DCGM测试"""
    print(f"\n=== 开始运行 {test_name} ===")
    
    # 确保日志目录存在
    os.makedirs("logs", exist_ok=True)
    
    # 运行测试
    cmd = ["python3", "ZQC.py", job_id, test_name, "0"]
    log_file = f"logs/{test_name}_run.log"
    
    try:
        with open(log_file, 'w') as f:
            result = subprocess.run(cmd, stdout=f, stderr=subprocess.STDOUT, text=True)
        
        if result.returncode == 0:
            print(f"✅ {test_name} 测试完成")
        else:
            print(f"❌ {test_name} 测试失败 (返回码: {result.returncode})")
        
        print(f"结果保存在: {log_file}")
        return result.returncode == 0
        
    except Exception as e:
        print(f"❌ 运行 {test_name} 时出错: {e}")
        return False

def main():
    """主函数"""
    print("=== 自动化DCGM测试启动 ===")
    print(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    
    # 进入脚本所在目录
    script_dir = os.path.dirname(os.path.abspath(__file__))
    os.chdir(script_dir)
    print(f"工作目录: {os.getcwd()}")
    
    # 获取机器信息
    ip, sn = get_machine_info()
    
    # 更新机器列表
    if not update_machine_list(ip, sn):
        print("❌ 无法更新机器列表，测试终止")
        return
    
    # 运行DCGM测试
    tests = [
        "NV_GPU_DCGM_R4_Stress",
        "NV_GPU_DCGM_MEM_Stress"
    ]
    
    results = {}
    for test in tests:
        results[test] = run_dcgm_test(test)
        time.sleep(2)  # 测试间隔
    
    # 输出测试总结
    print("\n=== 测试总结 ===")
    for test, success in results.items():
        status = "✅ 成功" if success else "❌ 失败"
        print(f"{test}: {status}")
    
    print(f"\n结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=== 自动化DCGM测试完成 ===")

if __name__ == "__main__":
    main()

