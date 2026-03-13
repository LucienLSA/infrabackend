"""
GPU BURN测试相关的数据模型
"""
from pydantic import BaseModel
from typing import List, Optional, Dict, Any
from datetime import datetime
from enum import Enum


class TestStatus(str, Enum):
    """测试状态枚举"""
    PENDING = "pending"
    RUNNING = "running"
    COMPLETED = "completed"
    FAILED = "failed"
    CANCELLED = "cancelled"


class ServerInfo(BaseModel):
    """服务器信息"""
    ip: str
    hostname: Optional[str] = None
    gpu_count: Optional[int] = None
    gpu_info: Optional[List[Dict[str, Any]]] = None
    status: str = "unknown"  # online, offline, error


class GPUBurnConfig(BaseModel):
    """GPU BURN测试配置"""
    duration: int = 60  # 测试持续时间（秒）
    memory_usage: float = 0.9  # 内存使用率 (0.1-1.0)
    matrix_size: int = 8192  # 矩阵大小
    servers: List[str] = []  # 目标服务器IP列表
    parallel_tests: bool = True  # 是否并行测试
    use_doubles: bool = False  # 使用双精度浮点数
    use_tensor_cores: bool = False  # 尝试使用Tensor Cores
    gpu_index: Optional[int] = None  # 指定GPU索引（None表示所有GPU）
    compare_kernel: str = "compare.ptx"  # 比较内核文件
    timeout_threshold: int = 30  # 超时阈值（秒）


class GPUBurnResult(BaseModel):
    """GPU BURN测试结果"""
    server_ip: str
    gpu_id: int
    test_id: str
    status: TestStatus
    start_time: Optional[datetime] = None
    end_time: Optional[datetime] = None
    duration: Optional[float] = None
    gflops: Optional[float] = None
    memory_used: Optional[float] = None
    temperature: Optional[float] = None
    power_usage: Optional[float] = None
    error_message: Optional[str] = None
    raw_output: Optional[str] = None


class GPUBurnTest(BaseModel):
    """GPU BURN测试任务"""
    test_id: str
    config: GPUBurnConfig
    status: TestStatus
    created_at: datetime
    started_at: Optional[datetime] = None
    completed_at: Optional[datetime] = None
    results: List[GPUBurnResult] = []
    total_servers: int = 0
    successful_servers: int = 0
    failed_servers: int = 0


class GPUBurnRequest(BaseModel):
    """GPU BURN测试请求"""
    duration: int = 60
    memory_usage: float = 0.9
    matrix_size: int = 8192
    servers: List[str]
    parallel_tests: bool = True
    use_doubles: bool = False
    use_tensor_cores: bool = False
    gpu_index: Optional[int] = None
    compare_kernel: str = "compare.ptx"
    timeout_threshold: int = 30


class GPUBurnResponse(BaseModel):
    """GPU BURN测试响应"""
    test_id: str
    status: TestStatus
    message: str
    estimated_duration: Optional[int] = None
