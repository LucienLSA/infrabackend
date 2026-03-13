# Celery 和 Paramiko 功能启动指南

本文档介绍了如何在 aidoc-backend 项目中启动和配置 Celery 和 Paramiko 相关功能。

## 1. 环境准备

在启动 Celery 和 Paramiko 功能之前，请确保已完成以下准备工作：

```bash
# 进入项目目录
cd /home/ubuntu/aidoc-backend

# 激活虚拟环境
source .venv/bin/activate

# 确保依赖已安装
pip install -r requirements.txt
```

## 2. 启动 Celery Worker

### 2.1 基本启动命令

```bash
# 在项目根目录下启动 Celery worker
cd /home/ubuntu/aidoc-backend
source .venv/bin/activate
PYTHONPATH=/home/ubuntu/aidoc-backend:$PYTHONPATH celery -A scripts.test-celery.python_celery_tasks worker --loglevel=info --pool=solo
```

### 2.2 后台启动方式

如果需要在后台运行 Celery worker：

```bash
# 输出到时间戳日志文件
cd /home/ubuntu/aidoc-backend
source .venv/bin/activate
PYTHONPATH=/home/ubuntu/aidoc-backend:$PYTHONPATH celery -A scripts.test-celery.python_celery_tasks worker --loglevel=info --pool=solo > celery_logs/celery_$(date +%Y%m%d_%H%M%S).log 2>&1 &
```

### 2.3 配置说明

- `--loglevel=info`: 设置日志级别为信息级别
- `--pool=solo`: 使用单进程池，适合开发环境调试
- `-A scripts.test-celery.python_celery_tasks`: 指定 Celery 应用模块路径
- `PYTHONPATH` 环境变量确保模块可以被正确导入

## 3. Paramiko 日志配置

### 3.1 日志目录位置

Paramiko 的 SSH 连接日志保存在以下目录：

```
/home/ubuntu/aidoc-backend/paramiko_log/
```

### 3.2 日志文件命名规则

- 日志文件按日期命名，格式为 `paramiko_ddmmyyyy.log`
- 例如：`paramiko_09022026.log` 表示 2026年2月9日的日志

### 3.3 日志内容

日志中会记录：
- SSH 连接建立过程
- 执行的命令
- 命令输出
- 错误信息

## 4. 启动 API 服务

确保在启动 Celery worker 的同时，API 服务也在运行：

```bash
# 编译并运行 API 服务
cd /home/ubuntu/aidoc-backend
go build -o api_server cmd/api/main.go
./api_server
```

## 5. 验证功能

### 5.1 测试 SSH 任务

启动服务后，可以通过 API 创建 SSH 任务：

```bash
# 登录获取访问令牌
curl -X POST http://192.168.110.141:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'

# 创建 SSH 任务
curl -X POST http://192.168.110.141:3000/api/v1/ssh/task \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "proxy_host": "192.168.110.130",
    "proxy_port": 22,
    "proxy_user": "eqt",
    "proxy_password": "eqt",
    "targets": [{
      "name": "eqt",
      "host": "192.168.110.131",
      "port": 22,
      "user": "eqt",
      "password": "eqt"
    }],
    "commands": ["echo \"Hello from SSH task\""],
    "timeout": 30,
    "save_log": true
  }'
```

### 5.2 检查任务状态

```bash
# 替换 YOUR_TASK_ID 为上一步返回的任务ID
curl -X GET http://192.168.110.141:3000/api/v1/ssh/task/YOUR_TASK_ID \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## 6. 常见问题排查

### 6.1 任务状态始终为 PENDING

**问题**: API 调用返回任务状态始终为 PENDING
**解决方案**: 
1. 检查 Celery worker 是否正在运行
2. 确认 Redis 服务是否可用
3. 验证 API 服务中的 Redis 键名与 Celery 存储的键名匹配 (`celery-task-meta-<task_id>`)

### 6.2 连接失败

**问题**: SSH 连接失败
**检查项**:
1. 确认目标主机的 IP 地址和端口是否可达
2. 验证用户名和密码是否正确
3. 检查防火墙设置是否允许 SSH 连接

### 6.3 Celery Worker 启动失败

**常见错误**: `No module named 'celery'`
**解决方案**: 确保已激活虚拟环境并安装了所有依赖

### 6.4 时区或时间戳错误

**问题**: 出现类似 "timestamp too large to convert to C _Pyv" 的错误
**解决方案**: 检查系统时间和时区设置是否正确

## 7. 维护建议

- 定期清理旧的 Celery 日志文件
- 监控 Redis 内存使用情况
- 定期检查 Paramiko 日志以了解 SSH 连接状况
- 在生产环境中考虑使用 systemd 或 supervisor 来管理 Celery worker 进程

## 8. 故障恢复

如果遇到严重问题需要重置系统：

1. 停止所有相关服务
2. 清空 Redis 数据库
3. 重启 Celery worker
4. 重启 API 服务

```bash
# 停止 Redis 数据库
redis-cli flushall

# 重新启动服务
# (按照前面章节的说明重新启动)
```