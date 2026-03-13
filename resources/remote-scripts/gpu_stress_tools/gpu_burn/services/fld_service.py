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

class FLDService:
    """FLD (Fault Localization and Diagnosis) 测试服务"""
    
    def __init__(self, ssh_service):
        self.ssh_service = ssh_service
        self.executor = ThreadPoolExecutor(max_workers=20)
        self.active_tests = {}
    
    async def install_fld(self, server_ip: str) -> Tuple[bool, str]:
        """在服务器上安装FLD工具"""
        try:
            # 检查是否已安装
            success, output, error = await self.ssh_service.execute_command(server_ip, "which fld")
            if success:
                return True, "FLD已安装"
            
            # 安装FLD依赖
            install_cmd = """
            apt update && 
            apt install -y python3-pip python3-dev build-essential &&
            pip3 install --upgrade pip &&
            pip3 install fld
            """
            
            success, output, error = await self.ssh_service.execute_command(server_ip, install_cmd)
            if not success:
                return False, f"FLD安装失败: {error}"
            
            return True, "FLD安装成功"
            
        except Exception as e:
            logger.error(f"FLD安装失败 {server_ip}: {e}")
            return False, str(e)
    
    async def run_fld_diagnosis(self, server_ip: str, test_id: str) -> Dict:
        """运行FLD诊断测试"""
        try:
            # 安装FLD
            success, message = await self.install_fld(server_ip)
            if not success:
                return {
                    "test_id": test_id,
                    "server_ip": server_ip,
                    "test_type": "fld_diagnosis",
                    "status": "failed",
                    "error": message,
                    "timestamp": datetime.now().isoformat()
                }
            
            # 运行FLD诊断
            cmd = "fld --diagnose --output-format json"
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd, timeout=1800)
            
            result = {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "fld_diagnosis",
                "status": "completed" if success else "failed",
                "return_code": 0 if success else -1,
                "output": output,
                "error": error,
                "timestamp": datetime.now().isoformat()
            }
            
            if success:
                try:
                    # 解析JSON结果
                    json_result = json.loads(output)
                    if json_result.get("status") == "healthy":
                        result["status"] = "passed"
                    else:
                        result["status"] = "failed"
                        result["error"] = f"FLD诊断发现问题: {json_result.get('issues', [])}"
                except:
                    result["status"] = "failed"
                    result["error"] = "无法解析FLD诊断结果"
            
            return result
            
        except Exception as e:
            logger.error(f"FLD诊断测试失败 {server_ip}: {e}")
            return {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "fld_diagnosis",
                "status": "failed",
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    async def run_fld_stress_test(self, server_ip: str, test_id: str, duration: int = 3600) -> Dict:
        """运行FLD压力测试"""
        try:
            # 安装FLD
            success, message = await self.install_fld(server_ip)
            if not success:
                return {
                    "test_id": test_id,
                    "server_ip": server_ip,
                    "test_type": "fld_stress",
                    "status": "failed",
                    "error": message,
                    "timestamp": datetime.now().isoformat()
                }
            
            # 运行FLD压力测试
            cmd = f"fld --stress --duration {duration} --output-format json"
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd, timeout=duration+300)
            
            result = {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "fld_stress",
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
                    if json_result.get("status") == "passed":
                        result["status"] = "passed"
                    else:
                        result["status"] = "failed"
                        result["error"] = f"FLD压力测试失败: {json_result.get('error', 'Unknown error')}"
                except:
                    result["status"] = "failed"
                    result["error"] = "无法解析FLD压力测试结果"
            
            return result
            
        except Exception as e:
            logger.error(f"FLD压力测试失败 {server_ip}: {e}")
            return {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "fld_stress",
                "status": "failed",
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    async def run_fld_memory_test(self, server_ip: str, test_id: str) -> Dict:
        """运行FLD内存测试"""
        try:
            # 安装FLD
            success, message = await self.install_fld(server_ip)
            if not success:
                return {
                    "test_id": test_id,
                    "server_ip": server_ip,
                    "test_type": "fld_memory",
                    "status": "failed",
                    "error": message,
                    "timestamp": datetime.now().isoformat()
                }
            
            # 运行FLD内存测试
            cmd = "fld --memory-test --output-format json"
            success, output, error = await self.ssh_service.execute_command(server_ip, cmd, timeout=1800)
            
            result = {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "fld_memory",
                "status": "completed" if success else "failed",
                "return_code": 0 if success else -1,
                "output": output,
                "error": error,
                "timestamp": datetime.now().isoformat()
            }
            
            if success:
                try:
                    # 解析JSON结果
                    json_result = json.loads(output)
                    if json_result.get("status") == "passed":
                        result["status"] = "passed"
                    else:
                        result["status"] = "failed"
                        result["error"] = f"FLD内存测试失败: {json_result.get('error', 'Unknown error')}"
                except:
                    result["status"] = "failed"
                    result["error"] = "无法解析FLD内存测试结果"
            
            return result
            
        except Exception as e:
            logger.error(f"FLD内存测试失败 {server_ip}: {e}")
            return {
                "test_id": test_id,
                "server_ip": server_ip,
                "test_type": "fld_memory",
                "status": "failed",
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    async def get_fld_info(self, server_ip: str) -> Dict:
        """获取FLD信息"""
        try:
            # 检查FLD是否安装
            success, output, error = await self.ssh_service.execute_command(server_ip, "which fld")
            if not success:
                return {
                    "installed": False,
                    "message": "FLD未安装"
                }
            
            # 获取FLD版本
            success, output, error = await self.ssh_service.execute_command(server_ip, "fld --version")
            version = output.strip() if success else "Unknown"
            
            return {
                "installed": True,
                "version": version,
                "message": "FLD信息获取成功"
            }
            
        except Exception as e:
            logger.error(f"获取FLD信息失败 {server_ip}: {e}")
            return {
                "installed": False,
                "message": f"获取FLD信息失败: {str(e)}"
            }
