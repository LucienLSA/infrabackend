# 用户管理与认证设计

## 概述
- 模块范围：HTTP 路由、认证中间件、认证服务、仓储与数据模型、配置策略
- 基础前缀：`/api/v1`；认证模块前缀：`/api/v1/auth`
- 令牌机制：JWT（`roles`嵌入令牌，登录时从数据库加载）

## 路由与中间件
- 路由装配：`internal/transport/http/router.go:52-59`（`/api`→`/v1`，模块注册）
- 授权链中间件：`internal/pkg/middleware/auth/authorizer.go:12-76`（统一认证与授权）
  - 公共路由判定：`authorizer.go:78-85`（`auth.public`）
  - 令牌提取：`authorizer.go:20-59`（`Authorization`、查询参数、`Sec-WebSocket-Protocol`、Cookie）
  - 角色策略匹配：`authorizer.go:87-112`（`auth.policy`）
- 模块注册：`internal/module/auth/module.go:17-27`（`/api/v1/auth`下挂载所有接口）

## 接口清单（`/api/v1/auth`）
- `POST /login` 登录 → `internal/transport/http/handler/v1/auth/handler.go:31-49`
- `POST /logout` 登出 → `handler.go:67-76`
- `POST /refresh` 刷新令牌 → `handler.go:52-64`
- `GET /me` 当前用户摘要 → `handler.go:79-86`
- `GET /userinfo` 当前用户详情 → `handler.go:89-96`
- `POST /users` 创建用户 → `handler.go:106-123`
- `PUT /users/:id` 更新用户 → `handler.go:133-155`
- `DELETE /users/:id` 删除用户 → `handler.go:157-174`
- `GET /users` 列出用户（支持过滤与分页） → `handler.go:176-217`

## 数据模型与表
- 账户表：`auth_info` → `internal/repo/auth/models.go:9-21`
- 角色表：`auth_groups` → `models.go:23-33`
- 账户-角色映射表：`auth_account_groups` → `models.go:34-41`
- 自动迁移注册：`models.go:43-45`

## 认证流程（JWT）
- 登录校验：`internal/service/auth/service.go:49-60`（`bcrypt`密码校验）
- 加载角色：`service.go:61-68` → `internal/repo/auth/repository.go:18-35`
- 生成令牌：`service.go:102-123`（claims含`sub/roles/nickname/iat/exp/jti`）
- 刷新令牌：`handler.go:52-64`（基于上下文当前用户）
- 登出撤销：`service.go:82-100`（内存黑名单，非持久化）

## 授权流程
- 首次登录：从数据库加载该用户的角色列表（`auth_account_groups`→`auth_groups`），将角色码数组写入JWT的`roles`（`service.go:61-68`、`service.go:102-123`）。
- 后续请求：不再查询数据库，统一在中间件中解析JWT获取`roles`（`authorizer.go:64-69`），并按策略进行方法+路径的匹配与角色校验（`authorizer.go:87-112`）。
- 公共路由：命中`auth.public`直接放行（无需令牌），见`authorizer.go:78-85`。
- 策略规则：`admin`角色拥有全局通行；`requiredRoles`为空表示“认证即可”；否则需至少拥有其一（`authorizer.go:91-107`）。
- 角色变更生效：已签发令牌不会自动更新`roles`；需重新登录或调用刷新令牌接口以获得包含最新角色的JWT。

## 授权策略（基于配置）
- 中间件挂载位置：`internal/transport/http/router.go:54`
- 公共路由：`configs/config.d/auth.yaml` 的 `auth.public`
- 策略匹配：`configs/config.d/auth.yaml` 的 `auth.policy`
  - 方法与路径通配：`*` 与 `/*`（`authorizer.go:114-126`）
  - `admin`超级权限直通：`authorizer.go:91-95`
  - `requiredRoles`为空表示“认证即可”：`authorizer.go:98-101`
  - 否则需至少拥有其一：`authorizer.go:101-107`

## 用户管理规则（服务层二次校验）
- 创建用户：仅`auth`或`admin`可创建；禁止赋予`auth`角色 → `service.go:190-207`
- 更新用户：仅`auth`或`admin`可更新；非管理员不可操作管理员；`auth`角色限制 → `service.go:210-231`
- 删除用户：仅`auth`或`admin`可删除；不可删除`admin` → `service.go:233-246`
- 列出用户：仅`auth`或`admin`可查询 → `service.go:257-279`

## 角色存储与变更
- 查询角色：`auth_account_groups`→`auth_groups` → `repository.go:18-35`
- 设置角色（自动创建缺失角色码）：`repository.go:171-197`、`repository.go:199-215`
- 变更生效：需重新登录或刷新令牌以获得最新`roles`

## 初始化与种子
- 管理员种子：`internal/repo/auth/repository.go:37-80`
  - 创建`admin`，密码来自 `configs/config.d/auth.yaml` 的 `auth.seedAdmin.password`
  - 授予所有策略涉及到的角色码 + `admin`

## 配置关键项
- 令牌：`tokenTTL`、`secret`、`issuer` → `internal/service/auth/service.go:39-47`
  - 默认`secret`：开发环境`aidoc-dev-secret`；生产必须显式配置 → `service.go:281-289`
- HTTP 前缀：`/api/v1` → `internal/transport/http/router.go:52-54`
- 数据库：MySQL DSN 在 `configs/config.d/database.yaml`；驱动初始化 → `internal/pkg/database/database.go`

## 错误与返回
- 未认证：401 → `authorizer.go:61-67`
- 无权限：403 → `authorizer.go:69-71`
- 处理器错误统一包装：`internal/transport/http/handler/v1/auth/handler.go`（`response.ErrWithMsg`）

## WebSocket 支持
- 令牌来源：`Sec-WebSocket-Protocol` 支持 `bearer-<base64>` 与 `bearer <raw>` → `authorizer.go:34-53`
- 授权规则与HTTP一致，走同一中间件与策略

## 安全要点
- 生产环境必须设置强`secret`；避免默认值
- 登出撤销在内存，重启后失效；如需强一致性可拓展持久化黑名单
- 管理员与敏感角色（如`auth`）受保护，防止越权授予与操作

## 缺失功能与设计
- 刷新令牌机制（双令牌）
  - access_token：短TTL（15–30分钟），包含`roles`，仅用于访问业务接口
  - refresh_token：长TTL（7–30天），仅用于续期；每次刷新旋转并失效旧的
  - claims：access含`sub/roles/nickname/iss/iat/exp/jti`；refresh含`sub/iss/iat/exp/jti/token_version`
  - 存储：`refresh_tokens`（`account_id/jti/token_hash/expires_at/issued_at/rotated_from_jti/ua/ip/device_id`），仅存哈希
  - 接口：`POST /auth/login` 返回双令牌；`POST /auth/refresh` 校验并旋转；`POST /auth/logout` 撤销当前会话
  - 配置：`auth.refreshTTL`、`auth.refresh.reloadRoles`、`auth.sessions.maxPerUser`
- 撤销一致性（持久化黑名单）
  - 存储：`revoked_tokens`（`jti/token_type/expires_at/account_id/reason`），Redis或MySQL
  - 校验：访问校验`access_token.jti`；刷新校验`refresh_token.jti`并验证存在于`refresh_tokens`
  - 清理：TTL或定时任务清理到期条目；跨实例一致生效
- 全设备会话管理
  - `POST /auth/logout_all`：撤销所有`refresh_token`或递增`token_version`
  - 会话配额：每用户最大活跃会话数；设备维度管理与撤销
- 角色变更即时生效
  - 刷新时重载角色（`auth.refresh.reloadRoles=true`），或令牌版本化（用户`token_version`递增）
  - 批量撤销旧`access_token`（负载较大，谨慎）
- 高权限安全增强
  - MFA（TOTP/WebAuthn）用于`admin`与`auth`
  - 审计与审批：角色授予/撤销双人审批与审计日志
  - 最小权限：细化角色，定期策略评审
- 登录安全与滥用防护
  - 速率限制与IP/用户名维度限流；429反馈
  - 失败锁定策略与强密码要求、历史密码不可重用
- 密钥管理与轮换
  - 多密钥与`kid`标识；轮换兼容窗口；KMS托管密钥
- 凭证与密码恢复
  - 忘记密码/重置流程：一次性短TTL票据，哈希存储，重置后撤销所有会话
- WebSocket长连接续期
  - 握手携带令牌；心跳周期校验过期与撤销；接近过期时客户端发送新`access_token`
- 策略配置治理
  - 规则去重与优先级；lint工具检查遗漏与过度开放
  - 预发布校验覆盖所有路由的策略与公共白名单
- 监控与审计
  - 指标：登录/刷新/登出次数、黑名单命中率、失败原因、会话体量
  - 告警：刷新重放、撤销命中异常、会话超限、MFA异常
- 迁移与落地建议
  - 阶段1：上线双令牌与持久化黑名单；客户端适配
  - 阶段2：角色刷新、生效策略与会话配额；设备管理与`logout_all`
  - 阶段3：MFA与审计治理、策略lint与指标告警；保留密钥轮换与回滚能力

## cURL 示例（默认开发地址 `http://127.0.0.1:3009`）
- 登录获取令牌：
  - `TOKEN=$(curl -s -X POST http://127.0.0.1:3009/api/v1/auth/login -H "Content-Type: application/json" -d '{"username":"admin","password":"admin123"}' | sed -n 's/.*"accessToken":"\\([^"]*\\)".*/\\1/p')`
- 刷新令牌：
  - `curl -s -X POST http://127.0.0.1:3009/api/v1/auth/refresh -H "Authorization: Bearer $TOKEN"`
- 用户列表：
  - `curl -s http://127.0.0.1:3009/api/v1/auth/users -H "Authorization: Bearer $TOKEN"`

## MySQL 查询示例
- 账户基础信息：
  - `SELECT id, username, nickname, remark, status FROM auth_info ORDER BY id DESC;`
- 账户的角色码：
  - `SELECT g.code FROM auth_groups g JOIN auth_account_groups ag ON ag.group_id = g.id WHERE ag.account_id = ?;`
- 聚合角色为逗号分隔：
  - `SELECT a.id AS ID, a.username AS Username, a.nickname AS Nickname, a.remark AS Remark, a.status AS Status, GROUP_CONCAT(g.code ORDER BY g.code SEPARATOR ',') AS Roles FROM auth_info a LEFT JOIN auth_account_groups ag ON ag.account_id = a.id LEFT JOIN auth_groups g ON g.id = ag.group_id GROUP BY a.id ORDER BY a.id DESC;`
