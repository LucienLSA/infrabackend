#!/usr/bin/env python3
"""
自动化FLD测试脚本
运行FLD fieldiag测试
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
        result = subprocess.run(['dmidecode', '-t', '1'], capture_output=True, text=True)
        if result.returncode == 0:
            sn = subprocess.run(['awk', '$0 ~ /Serial Number/ {print $NF}'], 
                              input=result.stdout, capture_output=True, text=True).stdout.strip()
        else:
            sn = f"AUTO_{int(time.time())}"
    except:
        sn = f"AUTO_{int(time.time())}"
    
    return ip, sn

def setup_blacklist():
    """设置NVIDIA驱动黑名单"""
    print("设置NVIDIA驱动黑名单...")
    blacklist_content = """blacklist nvidia
blacklist nvidia_uvm
blacklist nvidia_drm
blacklist nvidia_peermem
blacklist nvidia_modeset

install nvidia /bin/true
install nvidia_uvm  /bin/true
install nvidia_drm /bin/true
install nvidia_peermem /bin/true
install nvidia_modeset /bin/true
"""
    
    try:
        with open('/etc/modprobe.d/blacklist-nv.conf', 'w') as f:
            f.write(blacklist_content)
        print("✅ NVIDIA驱动黑名单设置完成")
        return True
    except Exception as e:
        print(f"❌ 设置黑名单失败: {e}")
        return False

def remove_blacklist():
    """移除NVIDIA驱动黑名单"""
    print("移除NVIDIA驱动黑名单...")
    try:
        if os.path.exists('/etc/modprobe.d/blacklist-nv.conf'):
            os.remove('/etc/modprobe.d/blacklist-nv.conf')
        print("✅ NVIDIA驱动黑名单移除完成")
        return True
    except Exception as e:
        print(f"❌ 移除黑名单失败: {e}")
        return False

def run_fld_test():
    """运行FLD测试"""
    print("\n=== 开始运行FLD测试 ===")
    
    # 确保日志目录存在
    os.makedirs("logs", exist_ok=True)
    
    # 检查FLD测试包
    fld_package = "Hoper_fieldiag_629-24287-XXXX-FLD-42658.tgz"
    if not os.path.exists(fld_package):
        print(f"❌ FLD测试包不存在: {fld_package}")
        print("请将FLD测试包文件放在当前目录下")
        return False
    
    # 解压测试包
    print("解压FLD测试包...")
    try:
        result = subprocess.run(['tar', '-xzf', fld_package], capture_output=True, text=True)
        if result.returncode != 0:
            print(f"❌ 解压失败: {result.stderr}")
            return False
        print("✅ 测试包解压完成")
    except Exception as e:
        print(f"❌ 解压出错: {e}")
        return False
    
    # 查找解压后的目录
    run_dir = None
    for item in os.listdir('.'):
        if os.path.isdir(item) and 'FLD' in item:
            run_dir = item
            break
    
    if not run_dir:
        print("❌ 未找到FLD测试目录")
        return False
    
    print(f"找到测试目录: {run_dir}")
    
    # 运行FLD测试
    timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
    stress_log = f"logs/fieldiag_stress_{timestamp}.log"
    check_log = f"logs/fieldiag_check_{timestamp}.log"
    
    print("开始运行FLD测试...")
    try:
        # 使用tmux运行测试
        cmd = ["tmux", "new-session", "-d", "-s", "fld_test", 
               f"cd {run_dir}; bash fieldiag.sh --no_bmc --level2"]
        
        result = subprocess.run(cmd, capture_output=True, text=True)
        if result.returncode != 0:
            print(f"❌ 启动测试失败: {result.stderr}")
            return False
        
        print("✅ FLD测试已启动，正在运行...")
        print("测试可能需要较长时间，请耐心等待...")
        
        # 等待测试完成并收集日志
        time.sleep(10)  # 等待测试启动
        
        # 尝试获取测试输出
        try:
            result = subprocess.run(['tmux', 'capture-pane', '-t', 'fld_test', '-p'], 
                                  capture_output=True, text=True)
            if result.returncode == 0:
                with open(stress_log, 'w') as f:
                    f.write(result.stdout)
        except:
            pass
        
        # 检查测试结果
        result_text = ""
        if os.path.exists(stress_log):
            with open(stress_log, 'r') as f:
                result_text = f.read()
        
        # 解析测试结果
        final_result = "UNKNOWN"
        if "Final Result:" in result_text:
            lines = result_text.split('\n')
            for line in lines[-10:]:  # 检查最后10行
                if "Final Result:" in line:
                    parts = line.split()
                    if len(parts) > 2:
                        final_result = parts[-1]
                    break
        
        # 记录检查结果
        mac_sn = get_machine_info()[1]
        with open(check_log, 'w') as f:
            f.write(f"{mac_sn},Stress,fieldiag,Final_Result,PASS,{final_result},{final_result},\n")
        
        print(f"测试结果: {final_result}")
        print(f"详细日志: {stress_log}")
        print(f"检查日志: {check_log}")
        
        # 清理tmux会话
        try:
            subprocess.run(['tmux', 'kill-session', '-t', 'fld_test'], 
                         capture_output=True, text=True)
        except:
            pass
        
        return final_result == "PASS"
        
    except Exception as e:
        print(f"❌ 运行FLD测试时出错: {e}")
        return False

def main():
    """主函数"""
    print("=== 自动化FLD测试启动 ===")
    print(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    
    # 进入脚本所在目录
    script_dir = os.path.dirname(os.path.abspath(__file__))
    os.chdir(script_dir)
    print(f"工作目录: {os.getcwd()}")
    
    # 获取机器信息
    ip, sn = get_machine_info()
    print(f"检测到机器信息: IP={ip}, SN={sn}")
    
    success = False
    try:
        # 设置黑名单
        if not setup_blacklist():
            print("❌ 无法设置黑名单，测试终止")
            return
        
        # 运行FLD测试
        success = run_fld_test()
        
    finally:
        # 清理：移除黑名单
        remove_blacklist()
    
    # 输出测试结果
    print("\n=== 测试总结 ===")
    if success:
        print("✅ FLD测试成功")
    else:
        print("❌ FLD测试失败")
    
    print(f"\n结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=== 自动化FLD测试完成 ===")

if __name__ == "__main__":
    main()
