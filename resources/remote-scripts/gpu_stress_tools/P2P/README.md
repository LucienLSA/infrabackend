# P2P 单机测试工具

这个文件夹包含能够独立运行P2P (Peer-to-Peer) 带宽测试的完整文件。

## 使用方法

1. 确保系统已安装必要的依赖：
   ```bash
   sudo apt update
   sudo apt install -y nvidia-cuda-toolkit
   ```

2. 运行测试：
   ```bash
   python3 auto_p2p_test.py
   ```

## 测试内容

- **NV_GPU_P2P_perf**: GPU P2P带宽测试

## 文件说明

- `auto_p2p_test.py`: 自动化P2P测试脚本
- `p2p_direct_test.py`: 简化的P2P直接测试脚本
- `p2pBandwidthLatencyTest`: P2P测试工具（二进制文件）
- `logs/`: 测试日志目录

## 测试指标

- **单向P2P启用**: 基准值 360 GB/s
- **双向P2P启用**: 基准值 760 GB/s

## 注意事项

- 需要NVIDIA GPU和CUDA环境
- 需要至少2块GPU进行P2P测试
- 测试结果会保存在logs目录中
