# Celery 接口测试指南

## 概述

本文档介绍如何测试 aidoc-backend 项目中的 Celery 接口功能。

## 架构说明

### 项目结构

```
aidoc-backend/
├── internal/
│   ├── pkg/celery/           # Celery 客户端实现
│   │   ├── client.go         # Celery 客户端
│   │   ├── factory.go        # 工厂方法
│   │   └── doc.go           # 文档
│   ├── service/celery/        # Celery 业务逻辑层
│   │   └── service.go        # 服务实现
│   ├── domain/celery/         # Celery 领域模型
│   │   └── types.go          # 类型定义
│   ├── transport/http/handler/v1/celery/  # HTTP 处理器
│   │   └── handler.go        # HTTP 处理器
│   └── module/celery/         # Celery 模块
│       └── module.go          # 模块注册
└── scripts/test-celery/       # 测试脚本
    ├── python_celery_tasks.py # Python Celery 任务定义
    ├── test_concurrency.py     # 并发测试脚本
    ├── test_celery_api.sh      # Shell API 测试脚本
    └── test_celery_api.py     # Python API 测试脚本
```

### 技术栈

- **后端**: Go (Gin 框架)
- **Celery**: Python (Celery 5.6.2)
- **消息队列**: Redis
- **协议**: REST API

## 接口说明

### 1. 同步调用任务

**接口**: `POST /api/v1/celery/call`

**描述**: 同步调用 Python Celery 任务并等待结果

**请求体**:
```json
{
  "task_name": "tasks.add",
  "args": [10, 20],
  "timeout": 10
}
```

**响应**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "task_id": "abc123",
    "result": 30,
    "status": "SUCCESS"
  }
}
```

### 2. 异步调用任务

**接口**: `POST /api/v1/celery/call-async`

**描述**: 异步调用 Python Celery 任务，不等待结果直接返回

**请求体**:
```json
{
  "task_name": "tasks.multiply",
  "args": [5, 6]
}
```

**响应**:
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "task_id": "def456",
    "status": "PENDING"
  }
}
```

## 测试准备

### 1. 启动 Redis 服务

```bash
# 检查 Redis 是否运行
redis-cli ping

# 如果未运行，启动 Redis
sudo systemctl start redis
```

### 2. 启动 Celery Worker

```bash
cd /home/ubuntu/aidoc-backend/scripts/test-celery
../../.venv/bin/celery -A python_celery_tasks worker --loglevel=info
```

### 3. 启动 Go API 服务

```bash
cd /home/ubuntu/aidoc-backend
go run cmd/api/main.go
```

### 4. 获取认证 Token

```bash
# 登录获取 Token
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

## 测试步骤

### 方法 1: 使用 Shell 脚本测试

```bash
cd /home/ubuntu/aidoc-backend/scripts/test-celery

# 赋予执行权限
chmod +x test_celery_api.sh

# 运行测试（替换 YOUR_TOKEN 为实际的 token）
./test_celery_api.sh YOUR_TOKEN
```

### 方法 2: 使用 Python 脚本测试

```bash
cd /home/ubuntu/aidoc-backend/scripts/test-celery

# 运行测试（替换 YOUR_TOKEN 为实际的 token）
../../.venv/bin/python test_celery_api.py YOUR_TOKEN
```

### 方法 3: 手动测试

#### 测试同步调用

```bash
curl -X POST http://localhost:3000/api/v1/celery/call \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "task_name": "tasks.add",
    "args": [10, 20],
    "timeout": 10
  }'
```

#### 测试异步调用

```bash
curl -X POST http://localhost:3000/api/v1/celery/call-async \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "task_name": "tasks.multiply",
    "args": [5, 6]
  }'
```

## 测试用例

### 1. 基本功能测试

- ✅ 同步调用任务
- ✅ 异步调用任务
- ✅ 长时间运行的任务
- ✅ 数据处理任务
- ✅ 回显任务

### 2. 并发测试

- ✅ 并发调用多个任务
- ✅ 验证任务并行执行

### 3. 异常测试

- ✅ 无效任务名称
- ✅ 缺少必需参数
- ✅ 超时处理

## 可用的 Python 任务

### tasks.add
加法任务

```json
{
  "task_name": "tasks.add",
  "args": [10, 20]
}
```

### tasks.multiply
乘法任务

```json
{
  "task_name": "tasks.multiply",
  "args": [5, 6]
}
```

### tasks.echo
回显任务

```json
{
  "task_name": "tasks.echo",
  "args": ["Hello"]
}
```

### tasks.process_data
数据处理任务

```json
{
  "task_name": "tasks.process_data",
  "args": [[1, 2, 3, 4, 5]]
}
```

### tasks.long_running_task
长时间运行的任务

```json
{
  "task_name": "tasks.long_running_task",
  "args": [3]
}
```

## 性能测试

### 并发测试脚本

```bash
cd /home/ubuntu/aidoc-backend/scripts/test-celery
../../.venv/bin/python test_concurrency.py
```

该脚本会：
1. 发送 5 个并发任务
2. 测量总执行时间
3. 计算并发效率

## 故障排查

### 问题 1: Redis 连接失败

**错误信息**: `Cannot connect to redis://localhost:6379/0`

**解决方案**:
```bash
# 检查 Redis 是否运行
redis-cli ping

# 启动 Redis
sudo systemctl start redis
```

### 问题 2: Celery Worker 未启动

**错误信息**: `No module named 'celery'`

**解决方案**:
```bash
# 使用虚拟环境中的 celery
cd /home/ubuntu/aidoc-backend/scripts/test-celery
../../.venv/bin/celery -A python_celery_tasks worker --loglevel=info
```

### 问题 3: API 服务未启动

**错误信息**: `Connection refused`

**解决方案**:
```bash
# 启动 API 服务
cd /home/ubuntu/aidoc-backend
go run cmd/api/main.go
```

### 问题 4: 认证失败

**错误信息**: `Unauthorized`

**解决方案**:
```bash
# 重新登录获取 Token
curl -X POST http://localhost:3000/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "admin123"
  }'
```

## 配置说明

### Celery 配置文件

位置: `configs/config.d/celery.yaml`

```yaml
celery:
  broker_url: "redis://localhost:6379/0"
  backend_url: "redis://localhost:6379/0"
  workers: 1
  task_timeout: 300
  result_backend_enabled: true
```

### 环境变量

可以通过环境变量覆盖配置：

```bash
export AIDOC_CELERY_BROKER_URL="redis://localhost:6379/0"
export AIDOC_CELERY_BACKEND_URL="redis://localhost:6379/0"
```

## 扩展开发

### 添加新的 Python 任务

编辑 `scripts/test-celery/python_celery_tasks.py`:

```python
@app.task(name='tasks.my_new_task')
def my_new_task(param1, param2):
    # 实现你的任务逻辑
    return {"result": "success"}
```

### 添加新的 Go 接口

1. 在 `internal/domain/celery/types.go` 中定义请求/响应类型
2. 在 `internal/service/celery/service.go` 中实现业务逻辑
3. 在 `internal/transport/http/handler/v1/celery/handler.go` 中添加 HTTP 处理器
4. 在 `internal/module/celery/module.go` 中注册路由

## 总结

通过以上步骤，你可以完整地测试 aidoc-backend 项目中的 Celery 接口功能。测试脚本涵盖了基本功能、并发性能和异常处理，确保系统的稳定性和可靠性。

如有问题，请参考故障排查部分或联系开发团队。
