"""
SSH连接服务
"""
import asyncio
import paramiko
import logging
import os
import subprocess
from typing import List, Dict, Optional, Tuple
from concurrent.futures import ThreadPoolExecutor
import time

logger = logging.getLogger(__name__)


class SSHService:
    """SSH连接服务"""
    
    def __init__(self, username: str = "user", password: str = "Zxcasd!@#", timeout: int = 10):
        self.username = username
        self.password = password
        self.timeout = timeout
        self.executor = ThreadPoolExecutor(max_workers=20)
        self.ssh_key_path = os.path.expanduser("~/.ssh/id_rsa")
        self.ssh_pub_key_path = os.path.expanduser("~/.ssh/id_rsa.pub")
    
    async def setup_ssh_keys(self) -> bool:
        """设置SSH密钥对"""
        try:
            # 检查是否已存在SSH密钥
            if os.path.exists(self.ssh_key_path) and os.path.exists(self.ssh_pub_key_path):
                logger.info("SSH密钥已存在")
                return True
            
            # 创建.ssh目录
            ssh_dir = os.path.dirname(self.ssh_key_path)
            os.makedirs(ssh_dir, mode=0o700, exist_ok=True)
            
            # 生成SSH密钥对
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                self.executor,
                self._generate_ssh_key_sync
            )
            
            return result
            
        except Exception as e:
            logger.error(f"Failed to setup SSH keys: {e}")
            return False
    
    def _generate_ssh_key_sync(self) -> bool:
        """同步生成SSH密钥"""
        try:
            cmd = [
                "ssh-keygen", "-t", "rsa", "-b", "4096",
                "-f", self.ssh_key_path,
                "-N", "",  # 无密码
                "-C", "aidoc-gpu-burn"
            ]
            
            result = subprocess.run(cmd, capture_output=True, text=True)
            if result.returncode == 0:
                logger.info("SSH密钥生成成功")
                return True
            else:
                logger.error(f"SSH密钥生成失败: {result.stderr}")
                return False
                
        except Exception as e:
            logger.error(f"SSH密钥生成异常: {e}")
            return False
    
    async def setup_passwordless_login(self, host: str) -> Tuple[bool, str]:
        """设置免密登录到指定主机"""
        try:
            # 首先确保SSH密钥存在
            if not await self.setup_ssh_keys():
                return False, "SSH密钥生成失败"
            
            # 读取公钥
            if not os.path.exists(self.ssh_pub_key_path):
                return False, "SSH公钥不存在"
            
            with open(self.ssh_pub_key_path, 'r') as f:
                public_key = f.read().strip()
            
            # 使用ssh-copy-id或手动复制公钥
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                self.executor,
                self._copy_ssh_key_sync,
                host,
                public_key
            )
            
            return result
            
        except Exception as e:
            logger.error(f"Failed to setup passwordless login to {host}: {e}")
            return False, str(e)
    
    def _copy_ssh_key_sync(self, host: str, public_key: str) -> Tuple[bool, str]:
        """同步复制SSH公钥到远程主机"""
        try:
            # 尝试使用ssh-copy-id
            cmd = [
                "ssh-copy-id", "-o", "StrictHostKeyChecking=no",
                f"{self.username}@{host}"
            ]
            
            # 使用expect或pexpect来自动输入密码
            import pexpect
            
            child = pexpect.spawn(' '.join(cmd))
            child.expect(['password:', 'Password:'], timeout=10)
            child.sendline(self.password)
            child.expect(pexpect.EOF, timeout=30)
            child.close()
            
            if child.exitstatus == 0:
                logger.info(f"SSH公钥已复制到 {host}")
                return True, "SSH公钥复制成功"
            else:
                logger.warning(f"ssh-copy-id失败，尝试手动方法: {host}")
                return self._manual_copy_ssh_key(host, public_key)
                
        except ImportError:
            # 如果没有pexpect，使用手动方法
            logger.info("pexpect未安装，使用手动方法复制SSH公钥")
            return self._manual_copy_ssh_key(host, public_key)
        except Exception as e:
            logger.error(f"ssh-copy-id失败: {e}")
            return self._manual_copy_ssh_key(host, public_key)
    
    def _manual_copy_ssh_key(self, host: str, public_key: str) -> Tuple[bool, str]:
        """手动复制SSH公钥"""
        try:
            # 连接到远程主机并添加公钥
            client = paramiko.SSHClient()
            client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            
            client.connect(
                hostname=host,
                username=self.username,
                password=self.password,
                timeout=self.timeout
            )
            
            # 创建.ssh目录
            stdin, stdout, stderr = client.exec_command("mkdir -p ~/.ssh && chmod 700 ~/.ssh")
            stdout.read()  # 等待命令完成
            
            # 添加公钥到authorized_keys
            stdin, stdout, stderr = client.exec_command(
                f"echo '{public_key}' >> ~/.ssh/authorized_keys && chmod 600 ~/.ssh/authorized_keys"
            )
            stdout.read()  # 等待命令完成
            
            client.close()
            
            logger.info(f"SSH公钥已手动复制到 {host}")
            return True, "SSH公钥手动复制成功"
            
        except Exception as e:
            logger.error(f"手动复制SSH公钥失败: {e}")
            return False, str(e)
    
    async def test_connection(self, host: str, auto_setup_passwordless: bool = True) -> Tuple[bool, str]:
        """测试SSH连接"""
        try:
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                self.executor, 
                self._test_connection_sync, 
                host
            )
            
            # 如果连接失败且启用了自动设置免密登录
            if not result[0] and auto_setup_passwordless:
                logger.info(f"SSH连接失败，尝试设置免密登录: {host}")
                setup_success, setup_message = await self.setup_passwordless_login(host)
                if setup_success:
                    # 重新测试连接
                    result = await loop.run_in_executor(
                        self.executor, 
                        self._test_connection_sync, 
                        host
                    )
                    if result[0]:
                        logger.info(f"免密登录设置成功: {host}")
                        return True, f"免密登录设置成功: {setup_message}"
                    else:
                        return False, f"免密登录设置后仍无法连接: {result[1]}"
                else:
                    return False, f"免密登录设置失败: {setup_message}"
            
            return result
        except Exception as e:
            logger.error(f"SSH connection test failed for {host}: {e}")
            return False, str(e)
    
    def _test_connection_sync(self, host: str) -> Tuple[bool, str]:
        """同步测试SSH连接"""
        try:
            client = paramiko.SSHClient()
            client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            
            # 尝试连接
            client.connect(
                hostname=host,
                username=self.username,
                password=self.password,
                timeout=self.timeout,
                allow_agent=False,
                look_for_keys=False
            )
            
            # 测试基本命令
            stdin, stdout, stderr = client.exec_command("echo 'SSH connection successful'")
            output = stdout.read().decode().strip()
            error = stderr.read().decode().strip()
            exit_code = stdout.channel.recv_exit_status()
            
            client.close()
            
            if exit_code == 0 and output == "SSH connection successful":
                return True, "Connection successful"
            else:
                return False, f"Command failed (exit code: {exit_code}): {error}"
                
        except paramiko.AuthenticationException as e:
            return False, f"Authentication failed: {str(e)}"
        except paramiko.SSHException as e:
            return False, f"SSH error: {str(e)}"
        except Exception as e:
            return False, f"Connection error: {str(e)}"
    
    async def execute_command(self, host: str, command: str) -> Tuple[bool, str, str]:
        """执行SSH命令"""
        try:
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                self.executor,
                self._execute_command_sync,
                host,
                command
            )
            return result
        except Exception as e:
            logger.error(f"Command execution failed on {host}: {e}")
            return False, "", str(e)
    
    def _execute_command_sync(self, host: str, command: str) -> Tuple[bool, str, str]:
        """同步执行SSH命令"""
        try:
            client = paramiko.SSHClient()
            client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            
            client.connect(
                hostname=host,
                username=self.username,
                password=self.password,
                timeout=self.timeout
            )
            
            stdin, stdout, stderr = client.exec_command(command)
            output = stdout.read().decode()
            error = stderr.read().decode()
            exit_code = stdout.channel.recv_exit_status()
            
            client.close()
            
            success = exit_code == 0
            return success, output, error
            
        except Exception as e:
            return False, "", str(e)
    
    async def upload_file(self, host: str, local_path: str, remote_path: str) -> Tuple[bool, str]:
        """上传文件到远程服务器"""
        try:
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                self.executor,
                self._upload_file_sync,
                host,
                local_path,
                remote_path
            )
            return result
        except Exception as e:
            logger.error(f"File upload failed to {host}: {e}")
            return False, str(e)
    
    def _upload_file_sync(self, host: str, local_path: str, remote_path: str) -> Tuple[bool, str]:
        """同步上传文件"""
        try:
            client = paramiko.SSHClient()
            client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            
            client.connect(
                hostname=host,
                username=self.username,
                password=self.password,
                timeout=self.timeout
            )
            
            sftp = client.open_sftp()
            sftp.put(local_path, remote_path)
            sftp.close()
            client.close()
            
            return True, "File uploaded successfully"
            
        except Exception as e:
            return False, str(e)
    
    async def download_file(self, host: str, remote_path: str, local_path: str) -> Tuple[bool, str]:
        """从远程服务器下载文件"""
        try:
            loop = asyncio.get_event_loop()
            result = await loop.run_in_executor(
                self.executor,
                self._download_file_sync,
                host,
                remote_path,
                local_path
            )
            return result
        except Exception as e:
            logger.error(f"File download failed from {host}: {e}")
            return False, str(e)
    
    def _download_file_sync(self, host: str, remote_path: str, local_path: str) -> Tuple[bool, str]:
        """同步下载文件"""
        try:
            client = paramiko.SSHClient()
            client.set_missing_host_key_policy(paramiko.AutoAddPolicy())
            
            client.connect(
                hostname=host,
                username=self.username,
                password=self.password,
                timeout=self.timeout
            )
            
            sftp = client.open_sftp()
            sftp.get(remote_path, local_path)
            sftp.close()
            client.close()
            
            return True, "File downloaded successfully"
            
        except Exception as e:
            return False, str(e)
    
    async def get_gpu_info(self, host: str) -> Tuple[bool, List[Dict], str]:
        """获取GPU信息"""
        try:
            # 尝试使用nvidia-smi获取GPU信息
            success, output, error = await self.execute_command(host, "nvidia-smi --query-gpu=index,name,memory.total,memory.used,temperature.gpu,power.draw --format=csv,noheader,nounits")
            
            if not success:
                return False, [], f"Failed to get GPU info: {error}"
            
            gpu_info = []
            for line in output.strip().split('\n'):
                if line.strip():
                    parts = line.split(', ')
                    if len(parts) >= 6:
                        gpu_info.append({
                            'index': int(parts[0]),
                            'name': parts[1],
                            'memory_total': float(parts[2]),
                            'memory_used': float(parts[3]),
                            'temperature': float(parts[4]) if parts[4] != 'N/A' else None,
                            'power_draw': float(parts[5]) if parts[5] != 'N/A' else None
                        })
            
            return True, gpu_info, ""
            
        except Exception as e:
            return False, [], str(e)
    
    async def test_multiple_servers(self, hosts: List[str]) -> Dict[str, Tuple[bool, str]]:
        """测试多个服务器的连接"""
        tasks = [self.test_connection(host) for host in hosts]
        results = await asyncio.gather(*tasks, return_exceptions=True)
        
        server_results = {}
        for i, host in enumerate(hosts):
            if isinstance(results[i], Exception):
                server_results[host] = (False, str(results[i]))
            else:
                server_results[host] = results[i]
        
        return server_results
