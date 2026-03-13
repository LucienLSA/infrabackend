# AIDOC Backend 使用与迁移指南

## 项目概览
- 技术栈：Go + Gin（HTTP），GORM（数据库），内置配置系统与脚本工具集
- 路由前缀：统一使用 `/api/v1/*`；健康检查为 `/api/v1/status`

---

## 环境准备
- Go 1.21+
- MySQL 5.7+/8.0，字符集建议 `utf8mb4`，排序规则建议 `utf8mb4_general_ci`
- Windows PowerShell 或 Linux/macOS Shell

---

## 配置系统
- 配置加载优先级（从高到低）：
  1. 环境变量（支持 `AIDOC_*` 前缀）
  2. `.env` 文件（可选，键值对格式）
  3. `configs/base.yaml`（基础配置）
  4. `configs/config.d/*.yaml`（分片配置）
  5. `configs/environments/<env>.yaml`（按环境）
  6. `configs/local.yaml`（本地覆盖）
- 关键配置项（摘录）：
  - `app`: `name`、`version`、`env`
  - `http`: `host`、`port`、`readTimeout`、`writeTimeout`
  - `log`: `level`
  - `database`: `dsn`、`maxIdleConns`、`maxOpenConns`、`autoMigrate`
  - `auth`: `secret`、`issuer`、`users[*].username/password/roles`
  - `ssh`: 仅保留 `private_key`、`passphrase`、`timeout`（IP、端口、用户名、密码改由任务 DSL 指定）
- 常用环境变量：
  - 示例：`APP_ENV=dev`、`HTTP_HOST=0.0.0.0`、`HTTP_PORT=3000`、`LOG_LEVEL=debug`
  - `AIDOC_APP_ENV=dev|prod`
  - `AIDOC_DATABASE_DSN`（覆盖 `database.dsn`）
  - 脚本专用：`API_BASE_URL`、`SMOKE_USERNAME`、`SMOKE_PASSWORD`

---

## 启动服务
- 构建与运行：
  - `go build ./...`
  - `go run ./cmd/api/main.go`
- 容器化（文件在 `scripts/docker/`）：
  - 本地：`docker compose -f scripts/docker/docker-compose.yml up -d`
  - 生产样例：`docker compose -f scripts/docker/docker-compose.prod.yml up -d`（需先准备环境变量，如 `AIDOC_DATABASE_DSN`、`AIDOC_AUTH_SECRET`）
- 访问健康检查：
  - `GET /api/v1/status`

---

## 数据库迁移（安全说明与日志）
- 自动迁移：
  - 启动时根据模型创建“缺失的表/列/索引”和“嵌入 SQL 索引”，不会覆盖或清空已有数据，也不会自动删除或缩窄列类型
  - 结构变更（如删除列、调整类型）通过按模块嵌入的 SQL 集执行（已记录进 `schema_migrations`）
- 迁移日志（控制台）：
  - `Applied SQL: <module> <migrations/xxx.sql>`（已应用的 SQL 文件）
  - `Migrated table: <table>`，随后逐列打印 `name type (length) null=<true|false> default=<value>`
- MySQL 注意事项：
  - 索引列长度统一 ≤ `varchar(191)`（兼容 `utf8mb4` 与老 InnoDB 限制）
  - JSON 列使用 `gorm.io/datatypes`，避免 `any/interface{}` 映射失败

---

## 脚本工具集

###  冒烟测试（Smoke）
- 路径：`scripts/smoke/main.go`
- 用途：在 CI/本地快速覆盖主要接口
- 用法：
  - `API_BASE_URL=http://localhost:3000 go run ./scripts/smoke`
- 默认账号：`SMOKE_USERNAME=admin`、`SMOKE_PASSWORD=admin123`（可通过配置/环境覆盖）
 - 说明：脚本会从源代码的路由构建器枚举已注册接口，自动识别公共路由与鉴权路由；带参数的路径与 POST 默认按可选处理

###  数据库导出（DBDump）
- 路径：`scripts/dbdump/main.go`
- 用途：交互式查看当前实例数据库列表、当前配置连接信息，并导出当前库的表结构与样本数据到日志文件
- 用法：
  - `go run ./scripts/dbdump`
- 交互流程：
  1. 输出 `SHOW DATABASES` 结果（全部库）
  2. 输出当前配置连接信息（user/host/name/dsn，不脱敏）
  3. 选择：`[1] view [2] delete [3] exit`
     - `view`：继续导出当前库中所有表的结构与样本数据
     - `delete`：删除当前配置所指向的“整库”（`DROP DATABASE`）
     - `exit`：退出
  4. 行数提示：`Rows per table (Enter for 10):` 直接回车默认 10，输入正整数指定 N 行
  5. 导出结果：日志文件写入项目目录 `logs/dbdump/aidoc-db-dump-<timestamp>.log`（控制台输出路径与预览行数，并给出查看命令）
  6. 预览控制：
     - 交互提示每表输出行数（回车默认 10）
     - 环境变量 `AIDOC_DBDUMP_PREVIEW_LINES` 控制控制台预览行数（默认 50，设为 0 跳过预览）

###  生成测试数据（Seed）
- 路径：`scripts/seed/main.go`
- 用途：为主要表生成合理的样本数据，便于联调与演示
- 用法：
  - 仅打印计划：`go run ./scripts/seed --modules=all --count=50 --dry-run`
  - 生成全部模块：`go run ./scripts/seed --modules=all --count=50`
  - 清表后重建样本：`go run ./scripts/seed --modules=all --count=50 --drop`
  - 生成子集：`go run ./scripts/seed --modules=software,tasks --count=20`
- `modules` 可选项：`software,tasks,gpu,cpu,storage,serverlist,envcheck,connection,all`
- 输出：每表打印生成总数和前 5 条示例（方便在交互窗口快速核对）

---

## 接口一览（/api/v1）

### 健康与系统
- `GET /api/v1/status`（查询健康状态，字段：`status`、`version`、`database`）
- `GET /api/v1/system/status`（查询系统状态，字段含运行时与服务器数量，详见下文）

### 认证与用户
- `POST /api/v1/auth/login`（登录，返回 `data.accessToken`）
- `POST /api/v1/auth/logout`（登出）
- `POST /api/v1/auth/refresh`（刷新令牌）
- `GET /api/v1/auth/me`（当前用户信息）
- `GET /api/v1/auth/userinfo`（用户详情）
- `POST /api/v1/auth/users`（创建用户）
- `PUT /api/v1/auth/users/:id`（更新用户）
- `DELETE /api/v1/auth/users/:id`（删除用户）
- `GET /api/v1/auth/users`（用户列表，支持 `username` 前缀查询）

### 菜单
- `GET /api/v1/menu/all` // 弃用

### 服务器列表聚合
- `GET /api/v1/server/list`
- `GET /api/v1/server/list/stats`

### GPU 服务器
- `GET /api/v1/gpu/server`
- `GET /api/v1/gpu/server/stats`
- `POST /api/v1/gpu/server/refresh`（可选）
- `GET /api/v1/gpu/server/:id/details`
- `GET /api/v1/gpu/server/refresh/stream`（SSE）
- 说明：列表接口现已支持 `page`、`page_size`、`search`、`id` 查询；建议通过列表查询唯一键获取单项，路径参数接口保留兼容。
- 测试与工具：
  - `POST /api/v1/gpu/stress/test`（GPU Burn/FLD/P2P 压测，返回 task_id，任务落库于 tasks 表）
  - `GET /api/v1/gpu/stress/tests`（任务列表）
  - `POST /api/v1/gpu/burn/test`（GPU Burn 压测，返回 task_id）
  - `GET /api/v1/gpu/burn/tests`
  - `POST /api/v1/gpu/fld/test/start`（单机 FLD，返回 task_id）
  - `POST /api/v1/gpu/p2p/test/start`（单机 P2P，返回 task_id）
  - 说明：压测/诊断默认会下发 `resources/remote-scripts/*` 中的脚本与工具。如需复用远端已有文件，可在请求体中使用以下可选字段跳过上传并指定路径：
    - 通用（stress/burn/p2p/fld）：`skip_upload`（bool，true 跳过下发）、`remote_dir`（远端工作目录）
    - 脚本类（stress/p2p/fld）：`script_path`（远端脚本绝对路径，未传则按目录默认）
    - 二进制类（stress burn/p2p）：`binary_path`（远端二进制绝对路径，未传则按目录默认）
    - GPU Stress 额外的子配置：`gpu_burn_config.duration/memory_usage`、`fld_config.duration`、`p2p_config.duration`

### CPU 服务器
- `GET /api/v1/cpu/server`
- `GET /api/v1/cpu/server/stats`
- `POST /api/v1/cpu/server/refresh`（可选）
- `POST /api/v1/cpu/server/test-connection`（示例体：`{"id":0,"ip":"127.0.0.1"}`）
- `GET /api/v1/cpu/server/:id/details`
- `GET /api/v1/cpu/server/refresh/stream`（SSE）
- 说明：列表接口现已支持 `page`、`page_size`、`search`、`id` 查询。

### 存储服务器
- `GET /api/v1/storage/server`
- `GET /api/v1/storage/server/stats`
- `POST /api/v1/storage/server/refresh`（可选）
- `GET /api/v1/storage/server/:id/details`
- `GET /api/v1/storage/server/refresh/stream`（SSE）
- 说明：列表接口现已支持 `page`、`page_size`、`search`、`id` 查询。

### 环境检查（EnvCheck）
- `GET /api/v1/env/check/history`
- `GET /api/v1/env/check/stats`
- `GET /api/v1/env/check/servers`
- `GET /api/v1/env/check/servers/:server_id`
- `POST /api/v1/env/check/execution/check`（请求体含 `server_ids`，单台时传 1 个）
- `GET /api/v1/env/check/execution/summary/:server_id`
- `GET /api/v1/env/check/execution/results/:server_id`
- `GET /api/v1/env/check/execution/batch-summary`
- `GET /api/v1/env/check/config`
- `GET /api/v1/env/check/config/:config_id`
- `GET /api/v1/env/check/config/default/:server_type`
- `GET /api/v1/env/check/config/stats/summary`
- 说明：`/env/check/servers`、`/env/check/history` 等列表已支持分页与查询；单项接口保留兼容。
- `POST /api/v1/env/check/config`
- `PUT /api/v1/env/check/config/:config_id`
- `DELETE /api/v1/env/check/config/:config_id`
- `POST /api/v1/env/check/upload-lld`
- `POST /api/v1/env/check/apply-parse-result`
- `GET /api/v1/env/check/upload-history`

### 拓扑检查（Topology）
- `GET /api/v1/topology/check`
  - 依赖外部 `venus_master` 数据库（配置项 `venusDatabase.dsn` 或环境变量 `AIDOC_VENUSDATABASE_DSN`）
  - 返回字段：`total_links`、`bad_links`、`normal_links`、`bad_nodes`、`issues[]`（包含 leaf/server/port/block/原因）

### 端接表（Connection Table）
- `GET /api/v1/connection/table/connections`
- `GET /api/v1/connection/table/stats`
- `GET /api/v1/connection/table/devices`
- `GET /api/v1/connection/table/ports`
- `GET /api/v1/connection/table/cables`
- `GET /api/v1/connection/table/export`
- `GET /api/v1/connection/table/devices/export`
- `GET /api/v1/connection/table/ports/export`
- `GET /api/v1/connection/table/cables/export`
- `DELETE /api/v1/connection/table/clear`

说明：`connections/devices/ports/cables` 列表均支持 `page`、`page_size`、`search`（以及 `device` 等筛选），返回体为数组，`X-Total-Count` 提供总数。

### 软件仓库（Software Repo）
- `GET /api/v1/software/repo/packages`
- `POST /api/v1/software/repo/packages`（注册包：名称/版本/架构/OS/仓库路径/大小）
- `PUT /api/v1/software/repo/packages/:id`（更新包元信息：版本/架构/仓库路径/大小；不再包含哈希）

### 软件安装（Software Install）
- `POST /api/v1/software/install/start`
- `GET /api/v1/software/install/tasks`
- `GET /api/v1/software/install/tasks/:task_id`
- `POST /api/v1/software/install/tasks/:task_id/retry`
- `GET /api/v1/software/install/templates`

说明：`/software/install/tasks` 支持 `page`、`page_size`、`task_id` 查询；返回体保持为 `tasks` 数组，`X-Total-Count` 提供总数。

### 通用任务与日志（Tasks Service）
- 任务接口：`POST /api/v1/tasks/start`、`GET /api/v1/tasks`、`GET /api/v1/tasks/:task_id`、`DELETE /api/v1/tasks/:task_id`、`DELETE /api/v1/tasks/:task_id/hard_delete`、`POST /api/v1/tasks/:task_id/retry`、`GET /api/v1/tasks/templates`
- 分目标接口：`GET /api/v1/tasks/:task_id/targets`、`GET /api/v1/tasks/:task_id/targets/:server_ip`、`DELETE /api/v1/tasks/:task_id/targets/:server_ip`
- 执行日志接口：`GET /api/v1/tasks/:task_id/logs`、`GET /api/v1/tasks/:task_id/logs/:server_ip`

表结构（新增）：
- `task_exec_logs`：`id, task_id, server_ip, phase, command, stdout, stderr, ok, created_at`
- 用途：按任务与 IP 溯源 SSH 执行命令与终端输出，支持时间序列检索与故障定位

### DCGM（GPU 监控）
- `GET /api/v1/dcgm/tests`
- `GET /api/v1/dcgm/test-types`
- `GET /api/v1/dcgm/status`

## WebSocket 接口
- 终端会话：`GET /api/v1/ws/terminal?ip=<IP>&rows=<int>&cols=<int>`；Header：`Authorization: Bearer <token>`；文本帧输入输出、`resize` 控制、心跳与空闲断开
- 统一广播：`GET /api/v1/ws/alerts`；Header：`Authorization: Bearer <token>`；每秒推送两类消息，前端通过 `type` 字段区分
  - 健康状态消息：`{"type":"health.status","data":{ "status": "running", "version": "<string>", "database": "connected|disconnected" }}`
  - 系统状态消息：`{"type":"system.status","data":{ "status": "running", "version": "<string>", "timestamp": "RFC3339", "ws_base_url": "ws://host:port", "goroutines": <int>, "alloc_bytes": <uint64>, "heap_alloc_bytes": <uint64>, "heap_inuse_bytes": <uint64>, "stack_inuse_bytes": <uint64>, "gc_count": <uint32>, "gc_pause_total_ns": <uint64>, "gpu_servers_count": <int>, "cpu_servers_count": <int>, "storage_servers_count": <int> }}`
- 任务推送：`GET /api/v1/tasks/ws`；Header：`Authorization: Bearer <token>`（当前权限配置允许匿名）；每 3 秒推送过去一周内的任务详情数组

- 若浏览器 WS 握手无法设置自定义头，可使用查询参数传递令牌：在连接 URL 末尾追加 `?token=<JWT>` 或 `?access_token=<JWT>`
- 亦支持通过子协议传递令牌：在 `Sec-WebSocket-Protocol` 中包含 `authorization, bearer-<base64JWT>`（或 `bearer <JWT>`）；服务端将从该头解析令牌
- 普通部署：`ws://<HTTP.Host>:<HTTP.Port>`；HTTPS 反代：`wss://<host>`（按代理头推导）

### 状态接口变更说明
- `/api/v1/status` 与 `/api/v1/system/status` 改为普通 `GET` 查询，分别返回当前健康与系统状态
- 实时更新统一通过 `WS /api/v1/ws/alerts` 广播，消息类型包含 `health.status` 与 `system.status`，频率每秒一次

### 统一响应约定
- 结构：`{ code, data, err, msg }`
- 成功：HTTP 状态 `200`，`code=0`；`data` 为业务数据，`err` 为空，`msg` 为空
- 失败：HTTP 状态 `200`，`code` 为错误枚举；当未显式提供 `msg` 时按错误码填充默认文案（如查询失败、更新失败、参数校验失败等）
- 前端判断建议：以 `httpStatus==200 && code==0` 作为成功条件；如历史逻辑依赖 `code==200`，请兼容 `code==0`


---

## 安全与运维建议
- 生产环境必须设置：
  - `auth.secret` 为强随机字符串
  - `database.dsn` 指向安全实例与库
- 索引与字符集：
  - 统一 `utf8mb4`，索引列使用 `varchar(191)`，避免超限导致 `BLOB/TEXT column ... used in key specification` 错误
- JSON 字段：
  - 使用 `datatypes.JSON`/`JSONMap` 存储；避免 `any/interface{}` 参与迁移
- 风险操作：
  - `scripts/dbdump` 的删除选项会执行 `DROP DATABASE`（整库删除），请谨慎使用并确认当前实例与库名

---

## 常见问题与解决
- 索引报错：
  - 错误：`BLOB/TEXT column 'task_id' used in key specification without a key length`
  - 解决：为索引字段显式设定 `varchar(191)` 或合理长度
- 迁移类型报错：
  - 错误：`failed to parse field: CheckItems, unsupported data type`
  - 解决：使用 `datatypes.JSONMap` 并标注列类型 `type:json`
- 健康检查 404：
  - 路径应为 `/api/v1/status`，不是 `/api/status`

---

## 输出示例与查看
- 连通性：先打印 URL，再打印非 200 的详细返回
- 冒烟：打印每个接口的状态码与错误
- dbdump：
  - 交互选择 + 每表结构 + 前 N 行数据；日志写入系统临时目录
  - Windows：`type "<log_path>" | more`
  - Linux/macOS：`less "<log_path>"`
- seed：每模块完成后打印“生成数量 + 前 5 条示例”

---

## 权限（WS）
- `configs/config.d/auth.yaml` 的 `auth.policy` 配置：
  - `/api/v1/ws/terminal` → `ws-terminal`
  - `/api/v1/ws/alerts` → `ws-alerts`
- 管理员在鉴权链中自动通过
### 通用任务（Tasks Service）
- 创建任务：`POST /api/v1/tasks/start`（请求体为通用 DSL JSON，见下文）
- 列表查询：`GET /api/v1/tasks?type=&name=&started_by=&status=&from=&to=&page=&page_size=`（全部任务信息）
- 详情查询：`GET /api/v1/tasks/:task_id`（返回主记录与分目标详情）
- 分目标列表：`GET /api/v1/tasks/:task_id/targets`（返回 `task_targets` 列表）
- 单目标查询：`GET /api/v1/tasks/:task_id/targets/:server_ip`（返回指定 IP 的分目标记录）
- 分目标删除：`DELETE /api/v1/tasks/:task_id/targets/:server_ip`（删除指定 IP 的分目标记录）
- 软取消：`DELETE /api/v1/tasks/:task_id`（标记为 `cancelled`，记录保留）
- 硬删除：`DELETE /api/v1/tasks/:task_id/hard_delete`（删除主记录与分目标记录）
- 指定重试：`POST /api/v1/tasks/:task_id/retry`（请求体：`{"targets": ["ip1","ip2"]}`；为空时默认重试失败/取消的目标）
- 模板列表：`GET /api/v1/tasks/templates`（返回示例 DSL）
- 实时广播：`GET /api/v1/ws/alerts`（推送 `tasks.status/update/complete`）

权限与鉴权：以上接口均受 `tasks:read`/`tasks:write` 控制；`admin` 角色总是放行。

取消与删除语义：
- 软取消：任务状态置为 `cancelled`，写入 `completed_at`，保留历史与聚合结果；适合保留审计与历史。
- 硬删除：真实删除任务主记录与所有分目标记录；不可恢复，仅用于数据清理或误操作回滚。

表结构说明：
- `tasks`（任务主表）：`task_id`、`type`、`name`、`started_by`、`status`、`payload`（DSL JSON）、`result`（聚合 JSON）、`logs_path`、时间戳（`created_at/started_at/updated_at/completed_at*` 可空指针）
- `task_targets`（分目标表）：`id`、`task_id`、`server_ip`、`status`、`message`、`attempt`、`started_at*`、`ended_at*`、`duration`、`last_error`、`updated_at`、`created_at`
- 说明：分目标表用于记录每台服务器的执行状态与错误信息，便于精确重试与审计；时间指针字段用于兼容 MySQL 严格模式，避免零值时间。

聚合与写回：任务完成或重试完成后，服务将聚合分目标状态并写入 `tasks.result`，同时设置 `status` 与 `completed_at`。

时间兼容修复：
- 为兼容 MySQL 严格模式，所有完成时间与结束时间改为可空指针类型；初始化不写零值时间，失败/完成时写入有效时间指针。

### 通用任务 DSL（前端使用指南）
- 顶层结构：
```
{
  "name": "任务名称",
  "type": "generic_exec",
  "started_by": "user_123",
  "proxy": { "ip": "<jump_ip>", "port": 22, "username": "<jump_user>", "password": "<jump_pwd>" },
  "targets": [
    {"ip": "10.0.0.1", "port": 22, "username": "root", "password": "<pwd>"},
    {"ip": "10.0.0.2", "port": 2222, "username": "admin", "password": "<pwd>"}
  ],
  "options": {
    "parallel": true,
    "timeout": 900,
    "retry": 1,
    "retry_interval": 3,
    "wait": false,
    "wait_timeout": 0,
    "env": { "HTTP_PROXY": "http://proxy" }
  },
  "steps": [
    {"name": "prep", "cd": "/tmp/aidoc"},
    {"name": "upload", "upload_path": "/tmp/aidoc/install.sh", "upload_data": "#!/usr/bin/env bash\napt-get update -y || true\napt-get install -y htop"},
    {"name": "run", "run": "chmod +x /tmp/aidoc/install.sh && nohup /tmp/aidoc/install.sh > install.log 2>&1", "sudo": true, "timeout": 600, "on_error": "continue"}
  ]
}
```
- 顶层字段：
  - `name`、`type`、`started_by`
  - `targets`：数组，至少 1 项；`ip` 必填，`port<=0` 时默认 `22`
  - `proxy`：可选跳板机（`ip/port/username/password`）
  - `options`：
    - `parallel`：是否并行按目标执行
    - `timeout`：默认的“步骤级”超时秒数（单步可覆盖）
    - `retry/retry_interval`：失败重试次数与间隔秒
    - `wait/wait_timeout`：同步等待与等待超时（当前版本为兼容字段）
    - `env`：任务级环境变量，合并到各步骤

- 步骤字段：
  - `name`：步骤名；留空时自动补齐为 `step-<index>`
  - `cd`：切换到指定工作目录（自动创建）
  - `upload_path/upload_data`：上传脚本或文件内容到远端路径（自动创建父目录）
  - `run`：执行命令（Linux/Unix 统一用 `bash -lc` 包装）
  - `sudo`：以 `sudo -n` 执行步骤命令
  - `timeout`：步骤超时秒数（内部用 `timeout` 包裹）
  - `depends_on`：依赖步骤列表（未满足依赖时按 `on_error` 决策）
  - `on_error`：为 `"continue"` 时不中断；否则中断并标记失败
  - `env`：步骤级环境变量（与顶层 `options.env` 合并）
  - `template`：步骤模板名（可选）

- 模板示例（`GET /api/v1/tasks/templates`）：
  - `apt-install`：`sudo apt-get update -y || true`、`sudo apt-get install -y <pkg>`
  - `yum-install`：`sudo yum makecache || true`、`sudo yum install -y <pkg>`
  - `upload-and-run`：上传到 `/tmp/aidoc/script.sh` 并运行 `chmod +x ... && /tmp/aidoc/script.sh`
  - `cd-and-run`：`cd: "/tmp/aidoc"`，`run: "ls -la"`
  - `ssh-echo`：串行执行 `echo hello`
  - `sys-info`：上传采集脚本到 `/tmp/aidoc/sysinfo.sh` 并以 `sudo` 运行采集

### 执行引擎说明
- 会话类型：使用交互式 SSH 会话执行命令，逐步收集输出。
- 命令包装：统一将 `run` 包装为 `bash -lc '<cmd>'`；指定 `timeout` 时包装为 `timeout <sec> bash -lc '<cmd>'`；`sudo=true` 时包装为 `sudo -n <cmd>`。
- 上传方式：`upload_path/upload_data` 采用 here-doc 写入；必要目录先行创建。
- 依赖与失败：未满足 `depends_on` 时按 `on_error` 决策；执行失败按 `retry/retry_interval` 进行重试。
- Windows 目标：默认面向 Linux/Unix；如为 Windows 请改造为 `cmd /c` 或 PowerShell。

### 执行日志与存储
- 表：`task_exec_logs`（逐阶段明细）与 `task_targets.logs`（目标时间线 JSON）。
- 收集与写入：服务在目标执行期间收集 `connect/dsl/cd/upload/run/target.completed` 等阶段的命令与输出，去重完全相同内容并在阶段失败或目标结束时批量落库。
- 查询返回：
  - `GET /api/v1/tasks/:task_id/logs` 优先返回 `task_exec_logs`；为空时回退到 `task_targets.logs` 并按 DSL 补齐 `command` 字段。
  - `GET /api/v1/tasks/:task_id/logs/:server_ip` 返回指定 IP 的执行阶段序列。
- 输出清洗：为避免颜色与控制序列干扰，日志的 `stdout/stderr` 会移除 ANSI/OSC 等控制序列并规范化换行。

- 令牌传递：
  - Header：`Authorization: Bearer <token>`
  - WS 连接可用查询参数：`?token=<JWT>` 或子协议 `authorization, bearer-<base64JWT>`

前端建议：
- 创建任务前可使用模板填充 DSL，再按页面或业务表单覆盖关键字段（targets/retry/timeout 等）
- 结果展示建议订阅 `/api/v1/ws/alerts` 的 `tasks.*` 事件并按任务 ID 增量更新 UI；卡片详情不随刷新清空，避免操作被打断。

### [2025-11-20] 变更记录
- 变更模块：`README.md`
- 架构调整：同步“通用任务 DSL”至当前任务服务格式，新增 `options.wait/wait_timeout`、`step.template`、默认端口与 `name` 自动规则；模板示例名称与语义更新。
- 联动影响：文档说明与以下实现保持一致：`internal/domain/tasks/dsl.go`、`internal/transport/http/handler/v1/tasks/rest.go`、`internal/service/tasks/service.go`。
- 遇到的问题：执行 `go build ./...` 构建成功，未发现错误。
