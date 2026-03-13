#!/usr/bin/env python3
"""
Python Celery 任务示例

使用方法:
1. 安装依赖: pip install celery redis
2. 启动 Worker: celery -A python_celery_tasks worker --loglevel=info
3. 从 Go 代码调用这些任务
"""

import os
from pathlib import Path

import yaml
from celery import Celery


def load_celery_urls():
    """
    从 configs/config.d/celery.yaml 读取 broker/backend，
    支持环境变量 AIDOC_CELERY_BROKER_URL / AIDOC_CELERY_BACKEND_URL 覆盖。
    """
    config_path = Path(__file__).resolve().parent.parent.parent / "configs" / "config.d" / "celery.yaml"
    default_url = "redis://localhost:6379/0"
    broker_url = default_url
    backend_url = default_url

    if config_path.exists():
        with config_path.open("r", encoding="utf-8") as f:
            data = yaml.safe_load(f) or {}
            celery_cfg = data.get("celery", {}) if isinstance(data, dict) else {}
            broker_url = celery_cfg.get("broker_url", broker_url)
            backend_url = celery_cfg.get("backend_url", backend_url)

    broker_url = os.getenv("AIDOC_CELERY_BROKER_URL", broker_url)
    backend_url = os.getenv("AIDOC_CELERY_BACKEND_URL", backend_url)
    return broker_url, backend_url


broker_url, backend_url = load_celery_urls()

# 创建 Celery 应用
# 注意：broker 和 backend URL 需要与 Go 配置中的一致
app = Celery(
    'tasks',
    # 优先读取 configs/config.d/celery.yaml，支持 AIDOC_CELERY_* 环境变量覆盖
    broker=broker_url,
    backend=backend_url
)

# 配置
app.conf.update(
    task_serializer='json',
    accept_content=['json'],
    result_serializer='json',
    timezone='Asia/Shanghai',  # 使用上海时区以匹配系统
    enable_utc=False,  # 不使用UTC时间
    result_expires=3600,  # 结果保留1小时
    task_ignore_result=False,  # 不忽略任务结果
    result_persistent=True,  # 持久化结果
)


@app.task(name='tasks.add')
def add(x, y):
    """
    加法任务示例
    
    参数:
        x: 第一个数字
        y: 第二个数字
    
    返回:
        两个数字的和
    """
    return x + y


@app.task(name='tasks.multiply')
def multiply(x, y):
    """
    乘法任务示例
    
    参数:
        x: 第一个数字
        y: 第二个数字
    
    返回:
        两个数字的积
    """
    return x * y


@app.task(name='tasks.process_data')
def process_data(data):
    """
    数据处理任务示例
    
    参数:
        data: 要处理的数据（可以是字典、列表等）
    
    返回:
        处理后的数据
    """
    if isinstance(data, dict):
        data['processed'] = True
        data['timestamp'] = __import__('datetime').datetime.now().isoformat()
    elif isinstance(data, list):
        data = [item * 2 for item in data]
    
    return {
        'status': 'success',
        'original': data,
        'processed': True
    }


@app.task(name='tasks.echo')
def echo(message):
    """
    回显任务示例
    
    参数:
        message: 要回显的消息
    
    返回:
        回显的消息
    """
    return f"Echo: {message}"


@app.task(name='tasks.long_running_task')
def long_running_task(duration):
    """
    长时间运行的任务示例
    
    参数:
        duration: 任务执行时间（秒）
    
    返回:
        任务完成信息
    """
    import time
    time.sleep(duration)
    return {
        'status': 'completed',
        'duration': duration,
        'message': f'Task completed after {duration} seconds'
    }


import random
import hashlib

def generate_task_log_filename(task_name_prefix="ssh_task"):
    """Generate a unique filename for log files"""
    import datetime
    import hashlib
    # Use a hash of current time and a random value to create unique filename
    current_time = datetime.datetime.now().strftime("%Y%m%d_%H%M%S_%f")
    time_hash = hashlib.md5(current_time.encode()).hexdigest()[:8]
    return f"/home/ubuntu/aidoc-backend/paramiko_log/{task_name_prefix}_{time_hash}.log"

@app.task(name='tasks.execute_ssh')
def execute_ssh(request_json):
    """
    执行 SSH 命令任务
    
    参数:
        request_json: 包含 SSH 连接信息和命令的 JSON 字符串
            {
                "proxy_host": "堡垒机地址",
                "proxy_port": 22,
                "proxy_user": "堡垒机用户名",
                "proxy_password": "堡垒机密码",
                "targets": [
                    {
                        "name": "目标服务器名称",
                        "host": "目标服务器地址",
                        "port": 22,
                        "user": "目标服务器用户名",
                        "password": "目标服务器密码"
                    }
                ],
                "commands": ["命令1", "命令2"],
                "timeout": 120
            }
    
    返回:
        执行结果的 JSON 字符串
    """
    import json
    import subprocess
    import sys
    from pathlib import Path
    
    try:
        request = json.loads(request_json)
        
        # 获取脚本路径
        script_dir = Path(__file__).resolve().parent.parent.parent / "scripts" / "ssh"
        script_path = script_dir / "ssh_executor.py"
        
        if not script_path.exists():
            return {
                'status': 'error',
                'message': f'SSH executor script not found: {script_path}'
            }
        
        # 构建命令参数
        bastion = {
            'host': request.get('proxy_host'),
            'port': request.get('proxy_port', 22),
            'user': request.get('proxy_user'),
            'password': request.get('proxy_password')
        }
        
        targets = []
        for target in request.get('targets', []):
            targets.append({
                'name': target.get('name'),
                'host': target.get('host'),
                'port': target.get('port', 22),
                'user': target.get('user'),
                'password': target.get('password')
            })
        
        commands = request.get('commands', [])
        timeout = request.get('timeout', 120)
        concurrency = request.get('concurrency', 1)
        
        # 构建命令
        import os
        os.makedirs("/home/ubuntu/aidoc-backend/paramiko_log", exist_ok=True)
        
        # Generate a simple unique log filename
        import datetime
        import traceback
        try:
            timestamp = datetime.datetime.now().strftime("%Y%m%d_%H%M%S")
        except Exception as e:
            print(f"Datetime error: {e}")
            traceback.print_exc()
            raise
        import random
        try:
            random_id = str(random.randint(1000, 9999))
        except Exception as e:
            print(f"Random error: {e}")
            traceback.print_exc()
            raise
        log_file_path = f"/home/ubuntu/aidoc-backend/paramiko_log/ssh_task_{timestamp}_{random_id}.log"
        
        cmd = [
            sys.executable,
            str(script_path),
            '--bastion', json.dumps(bastion),
            '--targets', json.dumps(targets),
            '--commands', json.dumps(commands),
            '--concurrency', str(concurrency),
            '--timeout', str(timeout),
            '--log-file', log_file_path
        ]
        
        # 验证并限制超时值，防止过大的数值导致问题
        import math
        max_timeout = 3600  # 1小时上限
        effective_timeout = min(timeout + 60, max_timeout)
        
        # 确保effective_timeout是一个合理的值
        if not isinstance(effective_timeout, (int, float)) or effective_timeout <= 0 or math.isinf(effective_timeout) or math.isnan(effective_timeout):
            effective_timeout = 300  # 默认5分钟
        
        # 执行命令
        import subprocess
        try:
            result = subprocess.run(
                cmd,
                capture_output=True,
                text=True,
                timeout=effective_timeout
            )
        except Exception as e:
            # Handle the specific error about timestamp
            import traceback
            error_msg = f'Unexpected error: {str(e)}'
            print(error_msg)
            traceback.print_exc()
            return {
                'status': 'error',
                'message': error_msg,
                'results': []
            }
        
        if result.returncode == 0:
            return {
                'status': 'success',
                'results': json.loads(result.stdout)
            }
        else:
            return {
                'status': 'error',
                'message': result.stderr,
                'results': []
            }
            
    except subprocess.TimeoutExpired:
        return {
            'status': 'error',
            'message': 'SSH command execution timeout',
            'results': []
        }
    except json.JSONDecodeError as e:
        return {
            'status': 'error',
            'message': f'Invalid JSON request: {str(e)}',
            'results': []
        }
    except Exception as e:
        return {
            'status': 'error',
            'message': f'Unexpected error: {str(e)}',
            'results': []
        }


@app.task(name='tasks.upload_file')
def upload_file(request_json):
    """
    上传文件任务
    
    参数:
        request_json: 包含 SSH 连接信息和文件路径的 JSON 字符串
            {
                "proxy_host": "堡垒机地址",
                "proxy_port": 22,
                "proxy_user": "堡垒机用户名",
                "proxy_password": "堡垒机密码",
                "targets": [
                    {
                        "name": "目标服务器名称",
                        "host": "目标服务器地址",
                        "port": 22,
                        "user": "目标服务器用户名",
                        "password": "目标服务器密码"
                    }
                ],
                "local_path": "本地文件路径",
                "remote_path": "远程文件路径",
                "timeout": 300
            }
    
    返回:
        上传结果的 JSON 字符串
    """
    import json
    import subprocess
    import sys
    from pathlib import Path
    
    try:
        request = json.loads(request_json)
        
        # 获取脚本路径
        script_dir = Path(__file__).resolve().parent.parent.parent / "scripts" / "ssh"
        script_path = script_dir / "ssh_uploader.py"
        
        if not script_path.exists():
            return {
                'status': 'error',
                'message': f'SSH uploader script not found: {script_path}'
            }
        
        # 构建命令参数
        bastion = {
            'host': request.get('proxy_host'),
            'port': request.get('proxy_port', 22),
            'user': request.get('proxy_user'),
            'password': request.get('proxy_password')
        }
        
        targets = []
        for target in request.get('targets', []):
            targets.append({
                'name': target.get('name'),
                'host': target.get('host'),
                'port': target.get('port', 22),
                'user': target.get('user'),
                'password': target.get('password')
            })
        
        local_path = request.get('local_path')
        remote_path = request.get('remote_path')
        timeout = request.get('timeout', 300)
        concurrency = request.get('concurrency', 1)
        
        # 构建命令
        import os
        os.makedirs("/home/ubuntu/aidoc-backend/paramiko_log", exist_ok=True)
        
        # Generate a simple unique log filename
        import datetime
        import traceback
        try:
            timestamp = datetime.datetime.now().strftime("%Y%m%d_%H%M%S")
        except Exception as e:
            print(f"Datetime error: {e}")
            traceback.print_exc()
            raise
        import random
        try:
            random_id = str(random.randint(1000, 9999))
        except Exception as e:
            print(f"Random error: {e}")
            traceback.print_exc()
            raise
        log_file_path = f"/home/ubuntu/aidoc-backend/paramiko_log/ssh_upload_task_{timestamp}_{random_id}.log"
        
        cmd = [
            sys.executable,
            str(script_path),
            '--bastion', json.dumps(bastion),
            '--targets', json.dumps(targets),
            '--local-path', local_path,
            '--remote-path', remote_path,
            '--concurrency', str(concurrency),
            '--timeout', str(timeout),
            '--log-file', log_file_path
        ]
        
        # 验证并限制超时值，防止过大的数值导致问题
        import math
        max_timeout = 3600  # 1小时上限
        effective_timeout = min(timeout + 60, max_timeout)
        
        # 确保effective_timeout是一个合理的值
        if not isinstance(effective_timeout, (int, float)) or effective_timeout <= 0 or math.isinf(effective_timeout) or math.isnan(effective_timeout):
            effective_timeout = 300  # 默认5分钟
        
        # 执行命令
        import subprocess
        try:
            result = subprocess.run(
                cmd,
                capture_output=True,
                text=True,
                timeout=effective_timeout
            )
        except Exception as e:
            # Handle the specific error about timestamp
            import traceback
            error_msg = f'Unexpected error: {str(e)}'
            print(error_msg)
            traceback.print_exc()
            return {
                'status': 'error',
                'message': error_msg,
                'results': []
            }
        
        if result.returncode == 0:
            return {
                'status': 'success',
                'results': json.loads(result.stdout)
            }
        else:
            return {
                'status': 'error',
                'message': result.stderr,
                'results': []
            }
            
    except subprocess.TimeoutExpired:
        return {
            'status': 'error',
            'message': 'File upload timeout',
            'results': []
        }
    except json.JSONDecodeError as e:
        return {
            'status': 'error',
            'message': f'Invalid JSON request: {str(e)}',
            'results': []
        }
    except Exception as e:
        return {
            'status': 'error',
            'message': f'Unexpected error: {str(e)}',
            'results': []
        }


if __name__ == '__main__':
    # 可以直接运行此文件来测试任务
    # python python_celery_tasks.py
    print("Celery tasks defined. Start worker with:")
    print("celery -A python_celery_tasks worker --loglevel=info")
