#!/usr/bin/env python3
"""
简化的P2P直接测试脚本
不依赖任何框架，直接运行P2P测试
"""

import os
import subprocess
import time
from datetime import datetime

def check_cuda_environment():
    """检查CUDA环境"""
    try:
        # 检查nvidia-smi
        result = subprocess.run(['nvidia-smi'], capture_output=True, text=True)
        if result.returncode != 0:
            print("❌ nvidia-smi不可用，请检查NVIDIA驱动")
            return False
        
        # 检查GPU数量
        result = subprocess.run(['nvidia-smi', '--list-gpus'], capture_output=True, text=True)
        if result.returncode == 0:
            gpu_count = len([line for line in result.stdout.split('\n') if 'GPU' in line])
            print(f"✅ 检测到 {gpu_count} 块GPU")
            if gpu_count < 2:
                print("❌ P2P测试需要至少2块GPU")
                return False
            return True
        else:
            print("❌ 无法检测GPU")
            return False
            
    except FileNotFoundError:
        print("❌ nvidia-smi命令不存在，请安装NVIDIA驱动")
        return False

def check_p2p_tool():
    """检查P2P测试工具"""
    tool_path = "p2pBandwidthLatencyTest"
    if os.path.exists(tool_path):
        print(f"✅ 找到P2P测试工具: {tool_path}")
        return True
    else:
        print(f"❌ P2P测试工具不存在: {tool_path}")
        print("请将p2pBandwidthLatencyTest文件放在当前目录下")
        return False

def run_p2p_bandwidth_test():
    """运行P2P带宽测试"""
    print("\n=== 开始运行P2P带宽测试 ===")
    
    # 创建日志目录
    os.makedirs("logs", exist_ok=True)
    
    # 检查工具
    if not check_p2p_tool():
        return False
    
    # 设置工具权限
    try:
        subprocess.run(['chmod', '+x', 'p2pBandwidthLatencyTest'], capture_output=True)
    except:
        pass
    
    # 运行P2P测试
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    log_file = f"logs/p2p_bandwidth_{timestamp}.log"
    
    # 清理旧的日志文件
    try:
        import glob
        old_logs = glob.glob("logs/p2p_bandwidth_*.log")
        for old_log in old_logs:
            if os.path.exists(old_log):
                os.remove(old_log)
                print(f"清理旧日志文件: {old_log}")
    except Exception as e:
        print(f"清理旧日志文件时出错: {e}")
    
    print("开始运行P2P带宽测试...")
    print("注意：测试可能需要几分钟时间，请耐心等待...")
    
    try:
        # 先尝试基本参数，如果失败再尝试其他参数
        cmd = ["./p2pBandwidthLatencyTest"]
        
        with open(log_file, 'w') as f:
            f.write(f"=== P2P带宽测试 ===\n")
            f.write(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"执行命令: {' '.join(cmd)}\n\n")
            
            print(f"执行命令: {' '.join(cmd)}")
            result = subprocess.run(cmd, stdout=f, stderr=subprocess.STDOUT, text=True, timeout=600)
            
            f.write(f"\n=== 测试结束 ===\n")
            f.write(f"结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"返回码: {result.returncode}\n")
            
            print(f"P2P工具执行完成，返回码: {result.returncode}")
            if result.returncode != 0:
                print(f"P2P工具执行失败，返回码: {result.returncode}")
                print("尝试使用默认参数重新运行...")
                # 如果失败，尝试使用默认参数
                cmd_default = ["./p2pBandwidthLatencyTest"]
                print(f"重新执行命令: {' '.join(cmd_default)}")
                result = subprocess.run(cmd_default, stdout=f, stderr=subprocess.STDOUT, text=True, timeout=600)
                f.write(f"\n=== 重新测试 ===\n")
                f.write(f"重新执行命令: {' '.join(cmd_default)}\n")
                f.write(f"重新测试返回码: {result.returncode}\n")
        
        if result.returncode != 0:
            print(f"❌ P2P测试失败 (返回码: {result.returncode})")
            return False
        
        # 解析和显示结果
        success = parse_and_display_results(log_file)
        
        # 显示详细日志内容
        print(f"\n=== 详细测试日志 ===")
        try:
            with open(log_file, 'r') as f:
                log_content = f.read()
                print(log_content)
        except Exception as e:
            print(f"读取详细日志失败: {e}")
        
        return success
        
    except subprocess.TimeoutExpired:
        print("❌ P2P测试超时")
        return False
    except Exception as e:
        print(f"❌ 运行P2P测试时出错: {e}")
        return False

def parse_and_display_results(log_file):
    """解析并显示测试结果"""
    results = {
        "uni_p2p_disable": None,
        "uni_p2p_enable": None,
        "bi_p2p_disable": None,
        "bi_p2p_enable": None
    }
    
    baselines = {
        "uni_p2p_enable": 360,
        "bi_p2p_enable": 760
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
                            # 对于P2P测试，我们取非对角线元素的最大值（排除自测）
                            non_diagonal_values = [v for i, v in enumerate(values) if i != int(parts[0])]
                            if non_diagonal_values:
                                max_value = max(non_diagonal_values)
                                if results[flag_index] is None or results[flag_index] < max_value:
                                    results[flag_index] = max_value
                    except ValueError:
                        continue
    
    except Exception as e:
        print(f"解析结果时出错: {e}")
        return False
    
    # 显示结果
    print("\n=== P2P测试结果 ===")
    success = True
    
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
    
    # 显示所有结果
    print("\n=== 完整测试结果 ===")
    for key, value in results.items():
        if value is not None:
            print(f"{key}: {value:.1f} GB/s")
        else:
            print(f"{key}: N/A")
    
    return success

def main():
    """主函数"""
    print("=== P2P直接测试工具 ===")
    print(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    
    # 检查当前目录
    script_dir = os.path.dirname(os.path.abspath(__file__))
    os.chdir(script_dir)
    print(f"工作目录: {os.getcwd()}")
    
    # 检查CUDA环境
    if not check_cuda_environment():
        print("❌ CUDA环境检查失败，测试终止")
        return
    
    # 运行P2P测试
    success = run_p2p_bandwidth_test()
    
    # 输出结果
    print("\n=== 测试总结 ===")
    if success:
        print("✅ P2P测试成功")
    else:
        print("❌ P2P测试失败")
    
    print(f"\n结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=== 测试完成 ===")

if __name__ == "__main__":
    main()
