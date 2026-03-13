import asyncio
import json
import os
import subprocess
import time
from datetime import datetime
from typing import Dict, List, Tuple, Optional
from concurrent.futures import ThreadPoolExecutor
import logging

logger = logging.getLogger(__name__)

class DCGMService:
    """DCGM测试服务"""
    
    def __init__(self, ssh_service):
        self.ssh_service = ssh_service
        self.executor = ThreadPoolExecutor(max_workers=20)
        self.active_tests = {}
    
    async def install_dcgm(self, server_ip: str) -> Tuple[bool, str]:
        """在服务器上安装DCGM"""
        try:
            # 启用持久模式
            await self.ssh_service.execute_command(server_ip, "nvidia-smi -pm 1")
            
            # 停止现有的nv-hostengine进程
            await self.ssh_service.execute_command(server_ip, "pkill -f nv-hostengine || true")
            await asyncio.sleep(5)
            
            # 更新包列表并安装DCGM
            install_cmd = "apt update && apt install -y datacenter-gpu-manager"
            success, output, error = await self.ssh_service.execute_command(server_ip, install_cmd)
            
            if not success:
                return False, f"DCGM安装失败: {error}"
            
            # 启动DCGM服务
            success, output, error = await self.ssh_service.execute_command(server_ip, "systemctl start nvidia-dcgm")
            if not success:
                return False, f"启动DCGM服务失败: {error}"
            
            # 等待服务启动
            await asyncio.sleep(30)
            
            # 检查服务状态
            success, output, error = await self.ssh_service.execute_command(server_ip, "systemctl is-active nvidia-dcgm")
            if not success or output.strip() != 'active':
                return False, "DCGM服务未正常运行"
            
            return True, "DCGM安装和启动成功"
            
        except Exception as e:
            logger.error(f"DCGM安装失败 {server_ip}: {e}")
            return False, str(e)
    
    async def run_dcgm_r4_test(self, server_ip: str, test_id: str) -> Dict:
        """运行DCGM R4诊断测试"""
        try:
            # 安装DCGM
            success, message = await self.install_dcgm(server_ip)
            if not success:
                return {
                    "test_id": test_id,
                    "server_ip": server_ip,
                    "test_type": "dcgm_r4",
                    "status": "failed",
                    "error": message,
                    "timestamp": datetime.now().isoformat()
                }
            
            # 运行R4测试
            cmd = "dcgmi diag -r 4"
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd, timeout=8400)
            
            result = {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "dcgm_r4",
                "status": "completed" if success else "failed",
                "return_code": 0 if success else -1,
                "output": output,
                "error": error,
                "timestamp": datetime.now().isoformat()
            }
            
            if success and 'FAIL' not in output.upper():
                result["status"] = "passed"
            else:
                result["status"] = "failed"
                if success:
                    result["error"] = "DCGM R4测试发现问题"
            
            return result
            
        except Exception as e:
            logger.error(f"DCGM R4测试失败 {server_ip}: {e}")
            return {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "dcgm_r4",
                "status": "failed",
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    async def run_dcgm_mem_test(self, server_ip: str, test_id: str, duration: int = 1800) -> Dict:
        """运行DCGM内存测试"""
        try:
            # 安装DCGM
            success, message = await self.install_dcgm(server_ip)
            if not success:
                return {
                    "test_id": test_id,
                    "server_ip": server_ip,
                    "test_type": "dcgm_mem",
                    "status": "failed",
                    "error": message,
                    "timestamp": datetime.now().isoformat()
                }
            
            # 运行内存测试
            cmd = f'dcgmi diag -r memtest -j -p "memtest.test0=true;memtest.test_duration={duration}"'
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd, timeout=duration+300)
            
            result = {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "dcgm_mem",
                "status": "completed" if success else "failed",
                "return_code": 0 if success else -1,
                "output": output,
                "error": error,
                "duration": duration,
                "timestamp": datetime.now().isoformat()
            }
            
            if success:
                try:
                    # 解析JSON结果
                    json_result = json.loads(output)
                    status = json_result["DCGM Diagnostic"]["test_categories"][0]["tests"][0]["test_summary"]["status"]
                    if status == "Pass":
                        result["status"] = "passed"
                    else:
                        result["status"] = "failed"
                        result["error"] = f"DCGM内存测试失败: {status}"
                except:
                    result["status"] = "failed"
                    result["error"] = "无法解析DCGM内存测试结果"
            
            return result
            
        except Exception as e:
            logger.error(f"DCGM内存测试失败 {server_ip}: {e}")
            return {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "dcgm_mem",
                "status": "failed",
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    async def run_dcgm_stress_test(self, server_ip: str, test_id: str, duration: int = 3600) -> Dict:
        """运行DCGM压力测试"""
        try:
            # 安装DCGM
            success, message = await self.install_dcgm(server_ip)
            if not success:
                return {
                    "test_id": test_id,
                    "server_ip": server_ip,
                    "test_type": "dcgm_stress",
                    "status": "failed",
                    "error": message,
                    "timestamp": datetime.now().isoformat()
                }
            
            # 运行压力测试
            cmd = f'dcgmi diag -r 1 -j -p "stress.test0=true;stress.test_duration={duration}"'
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd, timeout=duration+300)
            
            result = {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "dcgm_stress",
                "status": "completed" if success else "failed",
                "return_code": 0 if success else -1,
                "output": output,
                "error": error,
                "duration": duration,
                "timestamp": datetime.now().isoformat()
            }
            
            if success:
                try:
                    # 解析JSON结果
                    json_result = json.loads(output)
                    status = json_result["DCGM Diagnostic"]["test_categories"][0]["tests"][0]["test_summary"]["status"]
                    if status == "Pass":
                        result["status"] = "passed"
                    else:
                        result["status"] = "failed"
                        result["error"] = f"DCGM压力测试失败: {status}"
                except:
                    result["status"] = "failed"
                    result["error"] = "无法解析DCGM压力测试结果"
            
            return result
            
        except Exception as e:
            logger.error(f"DCGM压力测试失败 {server_ip}: {e}")
            return {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "dcgm_stress",
                "status": "failed",
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    async def get_dcgm_info(self, server_ip: str) -> Dict:
        """获取DCGM信息"""
        try:
            # 检查DCGM是否安装
            success, output, error = await self.ssh_service.execute_command(server_ip, "which dcgmi")
            if not success:
                return {
                    "installed": False,
                    "message": "DCGM未安装"
                }
            
            # 获取DCGM版本
            success, output, error = await self.ssh_service.execute_command(server_ip, "dcgmi --version")
            version = output.strip() if success else "Unknown"
            
            # 检查DCGM服务状态
            success, output, error = await self.ssh_service.execute_command(server_ip, "systemctl is-active nvidia-dcgm")
            service_status = output.strip() if success else "Unknown"
            
            return {
                "installed": True,
                "version": version,
                "service_status": service_status,
                "message": "DCGM信息获取成功"
            }
            
        except Exception as e:
            logger.error(f"获取DCGM信息失败 {server_ip}: {e}")
            return {
                "installed": False,
                "message": f"获取DCGM信息失败: {str(e)}"
            }
