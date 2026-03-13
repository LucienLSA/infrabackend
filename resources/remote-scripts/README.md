# 远程脚本清单

此目录汇总需要下发到被监控集群执行的脚本或工具包，来源均为 `python-old/`。Go 控制面只能引用这里的资源，严禁直接耦合到业务逻辑代码中。

## 目录

- `gpu_stress_tools/`：GPU 压测工具集合，包含 `gpu_burn` C/CUDA 工程、`FLD` 诊断脚本以及 `P2P` 带宽测试脚本。原位置：`python-old/gpu_stress_tools/`。
- `gpu_check_scripts/`：GPU 环境巡检脚本，主要执行驱动、固件与依赖检查。原位置：`python-old/gpu_check/scripts/`。
- `check_scratch/`：节点磁盘/网络等基础设施巡检脚本。原位置：`python-old/check_scratch/`。
- `dcgm/`：DCGM 相关的远程检测脚本，包含 `ZQC.py`、自动化入口 `auto_dcgm_test.py`、基础测试 `simple_dcgm_test.py` 及其依赖目录 `conf/`、`lib/`、`testcases/` 与 `stress_machine.list`。原位置：`python-old/dcgm/`。
- `gpu_tests/`：控制面下发到远程 GPU 节点执行的独立 Python 脚本（当前含 `smart_gpu_test.py`、`real_gpu_burn_test.py`）。原位置：`python-old/` 根目录。

> 迁移提醒：若后续在 `python-old/` 发现新的远程脚本，请移动（或同步）至本目录并在此文件登记用途与原路径。
