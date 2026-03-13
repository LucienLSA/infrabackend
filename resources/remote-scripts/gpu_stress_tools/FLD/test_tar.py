#!/usr/bin/env python3
"""
测试tar文件完整性
"""

import os
import subprocess
import tarfile

def test_tar_file():
    """测试tar文件完整性"""
    tar_file = "Hoper_fieldiag_629-24287-XXXX-FLD-42658.tgz"
    
    if not os.path.exists(tar_file):
        print(f"❌ 文件不存在: {tar_file}")
        return False
    
    print(f"文件大小: {os.path.getsize(tar_file)} 字节")
    
    # 使用tar命令测试
    print("使用tar命令测试文件完整性...")
    try:
        result = subprocess.run(['tar', '-tzf', tar_file], capture_output=True, text=True)
        if result.returncode == 0:
            print("✅ tar命令测试通过")
            print(f"文件列表（前10个）:")
            files = result.stdout.split('\n')[:10]
            for f in files:
                if f.strip():
                    print(f"  {f}")
        else:
            print(f"❌ tar命令测试失败: {result.stderr}")
            return False
    except Exception as e:
        print(f"❌ tar命令测试出错: {e}")
        return False
    
    # 使用Python tarfile模块测试
    print("\n使用Python tarfile模块测试...")
    try:
        with tarfile.open(tar_file, 'r:gz') as tar:
            print("✅ Python tarfile模块可以打开文件")
            members = tar.getmembers()
            print(f"包含 {len(members)} 个文件/目录")
            
            # 显示前几个文件
            print("文件列表（前10个）:")
            for i, member in enumerate(members[:10]):
                print(f"  {member.name}")
                
    except Exception as e:
        print(f"❌ Python tarfile模块测试失败: {e}")
        return False
    
    return True

if __name__ == "__main__":
    print("=== tar文件完整性测试 ===")
    if test_tar_file():
        print("\n✅ tar文件完整性测试通过")
    else:
        print("\n❌ tar文件完整性测试失败")
