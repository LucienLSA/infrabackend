# FLD 单机测试工具

这个文件夹包含能够独立运行FLD (Field Diagnostic) 测试的完整文件。

## 使用方法

1. 确保系统已安装必要的依赖：
   ```bash
   sudo apt update
   sudo apt install -y ipmitool tmux
   ```

2. 运行测试：
   ```bash
   python3 auto_fld_test.py
   ```

## 测试内容

- **NV_GPU_fieldiag_Stress**: FLD fieldiag测试

## 文件说明

- `auto_fld_test.py`: 自动化FLD测试脚本
- `fld_direct_test.py`: 简化的FLD直接测试脚本
- `fld_python_test.py`: 使用Python解压的FLD测试脚本（推荐使用）
- `test_tar.py`: tar文件完整性测试脚本
- `Hoper_fieldiag_629-24287-XXXX-FLD-42658.tgz`: FLD测试包文件
- `blacklist-nv.conf`: NVIDIA驱动黑名单配置
- `logs/`: 测试日志目录

## 快速开始

推荐使用Python版本的测试脚本：
```bash
# 方式1：使用Python解压版本（推荐）
python3 fld_python_test.py

# 方式2：使用标准版本
python3 fld_direct_test.py

# 方式3：测试tar文件完整性
python3 test_tar.py
```

## 注意事项

- 需要root权限运行
- 测试过程中会临时禁用NVIDIA驱动
- 测试完成后会自动恢复NVIDIA驱动
- 需要FLD测试包文件
