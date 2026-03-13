"""
GPU BURN测试服务
"""
import asyncio
import os
import uuid
import logging
from datetime import datetime
from typing import List, Dict, Optional, Tuple
from concurrent.futures import ThreadPoolExecutor

from ..models.gpu_burn_models import (
    GPUBurnConfig, GPUBurnTest, GPUBurnResult, 
    TestStatus, ServerInfo, GPUBurnRequest
)
from .ssh_service import SSHService

logger = logging.getLogger(__name__)


class GPUBurnService:
    """GPU BURN测试服务"""
    
    def __init__(self):
        self.ssh_service = SSHService()
        self.executor = ThreadPoolExecutor(max_workers=10)
        self.active_tests: Dict[str, GPUBurnTest] = {}
        self.gpu_burn_path = "/home/user/AIDOC/aidoc/apps/backend-python/gpu_burn"
    
    async def start_test(self, request: GPUBurnRequest) -> Tuple[str, str]:
        """启动GPU BURN测试"""
        test_id = str(uuid.uuid4())
        
        # 创建测试配置
        config = GPUBurnConfig(
            duration=request.duration,
            memory_usage=request.memory_usage,
            matrix_size=request.matrix_size,
            servers=request.servers,
            parallel_tests=request.parallel_tests,
            use_doubles=request.use_doubles,
            use_tensor_cores=request.use_tensor_cores,
            gpu_index=request.gpu_index,
            compare_kernel=request.compare_kernel,
            timeout_threshold=request.timeout_threshold
        )
        
        # 创建测试任务
        test = GPUBurnTest(
            test_id=test_id,
            config=config,
            status=TestStatus.PENDING,
            created_at=datetime.now(),
            total_servers=len(request.servers)
        )
        
        self.active_tests[test_id] = test
        
        # 异步启动测试
        asyncio.create_task(self._run_test(test_id))
        
        return test_id, "Test started successfully"
    
    async def _run_test(self, test_id: str):
        """运行GPU BURN测试"""
        test = self.active_tests[test_id]
        test.status = TestStatus.RUNNING
        test.started_at = datetime.now()
        
        try:
            # 1. 测试服务器连接
            logger.info(f"Testing connections to {len(test.config.servers)} servers")
            connection_results = await self.ssh_service.test_multiple_servers(test.config.servers)
            
            # 2. 获取GPU信息
            gpu_info_tasks = []
            for server_ip in test.config.servers:
                if connection_results[server_ip][0]:  # 连接成功
                    gpu_info_tasks.append(self._get_server_gpu_info(server_ip))
                else:
                    # 连接失败，创建失败结果
                    result = GPUBurnResult(
                        server_ip=server_ip,
                        gpu_id=0,
                        test_id=test_id,
                        status=TestStatus.FAILED,
                        error_message=f"SSH connection failed: {connection_results[server_ip][1]}"
                    )
                    test.results.append(result)
            
            # 等待GPU信息获取完成
            if gpu_info_tasks:
                gpu_info_results = await asyncio.gather(*gpu_info_tasks, return_exceptions=True)
                
                # 3. 编译和部署GPU-BURN
                await self._compile_and_deploy_gpu_burn(test_id)
                
                # 4. 执行GPU压测
                await self._execute_gpu_burn_tests(test_id, gpu_info_results)
            
            # 5. 更新测试状态
            test.completed_at = datetime.now()
            test.status = TestStatus.COMPLETED
            
            # 统计结果
            successful_results = [r for r in test.results if r.status == TestStatus.COMPLETED]
            failed_results = [r for r in test.results if r.status == TestStatus.FAILED]
            
            test.successful_servers = len(successful_results)
            test.failed_servers = len(failed_results)
            
            logger.info(f"Test {test_id} completed: {test.successful_servers} successful, {test.failed_servers} failed")
            
        except Exception as e:
            logger.error(f"Test {test_id} failed: {e}")
            test.status = TestStatus.FAILED
            test.completed_at = datetime.now()
    
    async def _get_server_gpu_info(self, server_ip: str) -> Tuple[str, List[Dict]]:
        """获取服务器GPU信息"""
        try:
            success, gpu_info, error = await self.ssh_service.get_gpu_info(server_ip)
            if success:
                return server_ip, gpu_info
            else:
                logger.warning(f"Failed to get GPU info from {server_ip}: {error}")
                return server_ip, []
        except Exception as e:
            logger.error(f"Error getting GPU info from {server_ip}: {e}")
            return server_ip, []
    
    async def _compile_and_deploy_gpu_burn(self, test_id: str):
        """在GPU服务器上编译GPU-BURN"""
        test = self.active_tests[test_id]
        
        # 在每台GPU服务器上编译GPU-BURN
        compilation_tasks = []
        for server_ip in test.config.servers:
            if server_ip in [r.server_ip for r in test.results if r.status == TestStatus.FAILED]:
                continue  # 跳过连接失败的服务器
            compilation_tasks.append(self._compile_gpu_burn_on_server(server_ip))
        
        if compilation_tasks:
            await asyncio.gather(*compilation_tasks, return_exceptions=True)
    
    async def _compile_gpu_burn_on_server(self, server_ip: str):
        """在GPU服务器上编译GPU-BURN"""
        try:
            # 创建GPU-BURN目录
            await self.ssh_service.execute_command(server_ip, "mkdir -p /tmp/gpu_burn")
            
            # 上传GPU-BURN源代码
            source_files = [
                'gpu_burn-drv.cpp',
                'compare.cu', 
                'Makefile'
            ]
            
            for file_name in source_files:
                local_path = os.path.join(self.gpu_burn_path, file_name)
                remote_path = f"/tmp/gpu_burn/{file_name}"
                await self.ssh_service.upload_file(server_ip, local_path, remote_path)
            
            # 在服务器上编译GPU-BURN
            compile_cmd = "cd /tmp/gpu_burn && make clean && make"
            success, output, error = await self.ssh_service.execute_command(server_ip, compile_cmd)
            
            if success:
                logger.info(f"GPU-BURN compiled successfully on {server_ip}")
                # 设置执行权限
                await self.ssh_service.execute_command(server_ip, "chmod +x /tmp/gpu_burn/gpu_burn")
            else:
                logger.error(f"Failed to compile GPU-BURN on {server_ip}: {error}")
                raise Exception(f"Compilation failed on {server_ip}: {error}")
                
        except Exception as e:
            logger.error(f"Error compiling GPU-BURN on {server_ip}: {e}")
            raise e
    
    
    async def _execute_gpu_burn_tests(self, test_id: str, gpu_info_results: List):
        """执行GPU压测"""
        test = self.active_tests[test_id]
        
        # 为每个服务器的每个GPU创建测试任务
        test_tasks = []
        for server_ip, gpu_info in gpu_info_results:
            if isinstance(gpu_info, Exception):
                continue
            
            for gpu in gpu_info:
                test_tasks.append(
                    self._run_gpu_burn_on_gpu(test_id, server_ip, gpu['index'])
                )
        
        # 执行所有测试任务
        if test_tasks:
            await asyncio.gather(*test_tasks, return_exceptions=True)
    
    async def _run_gpu_burn_on_gpu(self, test_id: str, server_ip: str, gpu_id: int):
        """在指定GPU上运行GPU-BURN测试"""
        test = self.active_tests[test_id]
        config = test.config
        
        # 创建测试结果对象
        result = GPUBurnResult(
            server_ip=server_ip,
            gpu_id=gpu_id,
            test_id=test_id,
            status=TestStatus.RUNNING,
            start_time=datetime.now()
        )
        
        test.results.append(result)
        
        try:
            # 构建GPU-BURN命令
            cmd_parts = ["/tmp/gpu_burn"]
            
            # 添加内存使用选项
            if config.memory_usage < 1.0:
                cmd_parts.append(f"-m {int(config.memory_usage * 100)}%")
            else:
                cmd_parts.append(f"-m {int(config.memory_usage * 100)}%")
            
            # 添加双精度选项
            if config.use_doubles:
                cmd_parts.append("-d")
            
            # 添加Tensor Cores选项
            if config.use_tensor_cores:
                cmd_parts.append("-tc")
            
            # 添加GPU索引选项
            if config.gpu_index is not None:
                cmd_parts.append(f"-i {config.gpu_index}")
            
            # 添加比较内核选项
            if config.compare_kernel != "compare.ptx":
                cmd_parts.append(f"-c {config.compare_kernel}")
            
            # 添加超时阈值选项
            if config.timeout_threshold != 30:
                cmd_parts.append(f"-stts {config.timeout_threshold}")
            
            # 添加测试持续时间
            cmd_parts.append(str(config.duration))
            
            # 设置CUDA_VISIBLE_DEVICES环境变量，并切换到正确的工作目录
            cmd = f"cd /tmp/gpu_burn && CUDA_VISIBLE_DEVICES={gpu_id} ./gpu_burn {' '.join(cmd_parts[1:])}"
            
            # 执行测试
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd)
            
            if success:
                # 解析输出结果
                self._parse_gpu_burn_output(result, output)
                result.status = TestStatus.COMPLETED
            else:
                result.status = TestStatus.FAILED
                result.error_message = error
            
            result.end_time = datetime.now()
            if result.start_time:
                result.duration = (result.end_time - result.start_time).total_seconds()
            
            logger.info(f"GPU-BURN test completed on {server_ip} GPU {gpu_id}: {result.status}")
            
        except Exception as e:
            result.status = TestStatus.FAILED
            result.error_message = str(e)
            result.end_time = datetime.now()
            logger.error(f"GPU-BURN test failed on {server_ip} GPU {gpu_id}: {e}")
    
    def _parse_gpu_burn_output(self, result: GPUBurnResult, output: str):
        """解析GPU-BURN输出结果"""
        try:
            result.raw_output = output
            
            # 解析GFLOPS
            for line in output.split('\n'):
                if 'GFLOPS' in line:
                    try:
                        gflops_str = line.split('GFLOPS')[0].split()[-1]
                        result.gflops = float(gflops_str)
                    except:
                        pass
                
                # 解析其他信息（温度、功耗等）
                if 'Temperature' in line:
                    try:
                        temp_str = line.split('Temperature')[1].split()[0]
                        result.temperature = float(temp_str)
                    except:
                        pass
                
                if 'Power' in line:
                    try:
                        power_str = line.split('Power')[1].split()[0]
                        result.power_usage = float(power_str)
                    except:
                        pass
                        
        except Exception as e:
            logger.warning(f"Failed to parse GPU-BURN output: {e}")
    
    async def get_test_status(self, test_id: str) -> Optional[GPUBurnTest]:
        """获取测试状态"""
        return self.active_tests.get(test_id)
    
    async def cancel_test(self, test_id: str) -> bool:
        """取消测试"""
        if test_id in self.active_tests:
            test = self.active_tests[test_id]
            if test.status in [TestStatus.PENDING, TestStatus.RUNNING]:
                test.status = TestStatus.CANCELLED
                test.completed_at = datetime.now()
                return True
        return False
    
    async def get_test_results(self, test_id: str) -> Optional[List[GPUBurnResult]]:
        """获取测试结果"""
        test = self.active_tests.get(test_id)
        return test.results if test else None
    
    async def cleanup_old_tests(self, max_age_hours: int = 24):
        """清理旧的测试记录"""
        current_time = datetime.now()
        to_remove = []
        
        for test_id, test in self.active_tests.items():
            if test.completed_at:
                age_hours = (current_time - test.completed_at).total_seconds() / 3600
                if age_hours > max_age_hours:
                    to_remove.append(test_id)
        
        for test_id in to_remove:
            del self.active_tests[test_id]
            logger.info(f"Cleaned up old test: {test_id}")
