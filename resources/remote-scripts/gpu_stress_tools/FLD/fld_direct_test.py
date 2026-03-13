#!/usr/bin/env python3
"""
简化的FLD直接测试脚本
不依赖任何框架，直接运行FLD测试
"""

import os
import subprocess
import time
from datetime import datetime

def check_dependencies():
    """检查依赖工具"""
    dependencies = ['ipmitool', 'tmux', 'dmidecode']
    missing = []
    
    for dep in dependencies:
        try:
            result = subprocess.run(['which', dep], capture_output=True, text=True)
            if result.returncode != 0:
                missing.append(dep)
        except:
            missing.append(dep)
    
    if missing:
        print(f"❌ 缺少依赖工具: {', '.join(missing)}")
        print("请安装缺少的工具:")
        print("  sudo apt update")
        print("  sudo apt install -y ipmitool tmux dmidecode")
        return False
    
    print("✅ 所有依赖工具可用")
    return True

def get_machine_serial():
    """获取机器序列号"""
    try:
        result = subprocess.run(['dmidecode', '-t', '1'], capture_output=True, text=True)
        if result.returncode == 0:
            sn = subprocess.run(['awk', '$0 ~ /Serial Number/ {print $NF}'], 
                              input=result.stdout, capture_output=True, text=True).stdout.strip()
            return sn
    except:
        pass
    return f"AUTO_{int(time.time())}"

def setup_nvidia_blacklist():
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

def remove_nvidia_blacklist():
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

def run_fieldiag_test():
    """运行fieldiag测试"""
    print("\n=== 开始运行FLD fieldiag测试 ===")
    
    # 创建日志目录
    os.makedirs("logs", exist_ok=True)
    
    # 检查FLD测试包
    fld_package = "Hoper_fieldiag_629-24287-XXXX-FLD-42658.tgz"
    print(f"检查测试包: {fld_package}")
    print(f"当前目录: {os.getcwd()}")
    print(f"目录内容: {os.listdir('.')}")
    
    if not os.path.exists(fld_package):
        print(f"❌ FLD测试包不存在: {fld_package}")
        print("请将FLD测试包文件放在当前目录下")
        return False
    else:
        print(f"✅ 找到测试包: {fld_package}")
    
    # 检查文件完整性
    print("检查FLD测试包完整性...")
    try:
        result = subprocess.run(['tar', '-tzf', fld_package], capture_output=True, text=True)
        if result.returncode != 0:
            print(f"❌ 测试包文件损坏: {result.stderr}")
            print("请检查文件是否完整下载")
            return False
        print("✅ 测试包文件完整")
    except Exception as e:
        print(f"❌ 检查文件完整性时出错: {e}")
        return False
    
    # 解压测试包
    print("解压FLD测试包...")
    try:
        result = subprocess.run(['tar', '-xzf', fld_package], capture_output=True, text=True)
        if result.returncode != 0:
            print(f"❌ 解压失败: {result.stderr}")
            print("可能的原因:")
            print("1. 文件下载不完整")
            print("2. 文件传输过程中损坏")
            print("3. 磁盘空间不足")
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
    log_file = f"logs/fieldiag_{timestamp}.log"
    
    # 清理旧的日志文件
    try:
        import glob
        old_logs = glob.glob("logs/fieldiag_*.log")
        for old_log in old_logs:
            if os.path.exists(old_log):
                os.remove(old_log)
                print(f"清理旧日志文件: {old_log}")
    except Exception as e:
        print(f"清理旧日志文件时出错: {e}")
    
    print("开始运行FLD测试...")
    print("注意：测试可能需要较长时间，请耐心等待...")
    
    try:
        # 直接运行测试
        cmd = ["bash", "fieldiag.sh", "--no_bmc", "--level2"]
        
        with open(log_file, 'w') as f:
            f.write(f"=== FLD fieldiag 测试 ===\n")
            f.write(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"测试目录: {run_dir}\n")
            f.write(f"执行命令: {' '.join(cmd)}\n\n")
            
            # 切换到测试目录并运行
            old_dir = os.getcwd()
            os.chdir(run_dir)
            
            try:
                result = subprocess.run(cmd, stdout=f, stderr=subprocess.STDOUT, text=True)
            finally:
                os.chdir(old_dir)
            
            f.write(f"\n=== 测试结束 ===\n")
            f.write(f"结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n")
            f.write(f"返回码: {result.returncode}\n")
        
        # 解析测试结果
        final_result = "UNKNOWN"
        if os.path.exists(log_file):
            with open(log_file, 'r') as f:
                content = f.read()
                if "Final Result:" in content:
                    lines = content.split('\n')
                    for line in lines[-10:]:  # 检查最后10行
                        if "Final Result:" in line:
                            parts = line.split()
                            if len(parts) > 2:
                                final_result = parts[-1]
                            break
        
        print(f"测试结果: {final_result}")
        print(f"详细日志: {log_file}")
        
        # 显示详细日志内容
        print(f"\n=== 详细测试日志 ===")
        try:
            with open(log_file, 'r') as f:
                log_content = f.read()
                print(log_content)
        except Exception as e:
            print(f"读取详细日志失败: {e}")
        
        # 记录检查结果
        mac_sn = get_machine_serial()
        check_log = f"logs/fieldiag_check_{timestamp}.log"
        with open(check_log, 'w') as f:
            f.write(f"{mac_sn},Stress,fieldiag,Final_Result,PASS,{final_result},{final_result},\n")
        
        return final_result == "PASS"
        
    except Exception as e:
        print(f"❌ 运行FLD测试时出错: {e}")
        return False

def main():
    """主函数"""
    print("=== FLD直接测试工具 ===")
    print(f"开始时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    
    # 检查当前目录
    script_dir = os.path.dirname(os.path.abspath(__file__))
    os.chdir(script_dir)
    print(f"工作目录: {os.getcwd()}")
    
    # 检查依赖
    if not check_dependencies():
        return
    
    # 获取机器信息
    sn = get_machine_serial()
    print(f"机器序列号: {sn}")
    
    success = False
    try:
        # 设置黑名单
        if not setup_nvidia_blacklist():
            print("❌ 无法设置黑名单，测试终止")
            return
        
        # 运行FLD测试
        success = run_fieldiag_test()
        
    finally:
        # 清理：移除黑名单
        remove_nvidia_blacklist()
    
    # 输出结果
    print("\n=== 测试总结 ===")
    if success:
        print("✅ FLD测试成功")
    else:
        print("❌ FLD测试失败")
    
    print(f"\n结束时间: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}")
    print("=== 测试完成 ===")

if __name__ == "__main__":
    main()
