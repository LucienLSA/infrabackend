# 认证刷新/撤销设计（v2，静态角色）

## 目标与原则
- 目标：实现独立`refresh_token`的旋转与持久化校验、跨实例/重启一致的撤销机制。
- 原则：令牌内`roles`不随角色变更自动更新；角色变更仅在用户重新登录时生效（刷新不重载角色）。

## 总体方案
- 双令牌：`access_token`（短TTL，承载`roles`）、`refresh_token`（长TTL，仅续期）。
- 管理策略：仅 `admin` 账户持有并使用 `refresh_token`；其他账户无刷新令牌。
- 会话与撤销：
  - `auth_sessions`表作为`refresh_token`的来源与旋转链，存哈希，不存原文。
  - `auth_revoked_tokens`表作为跨实例黑名单，记录被撤销的`access/refresh`的`jti`与过期时间。
- 静态角色：
  - 登录时加载角色并写入`access_token`。
  - 刷新时不查询数据库角色，使用会话中的`roles_snapshot`签发新的`access_token`。

## JWT Claims
- access_token（短TTL，15–30分钟）：
  - `sub`（账户ID）
  - `roles`（字符串数组）
  - `nickname`
  - `iss/iat/exp`
  - `jti`（唯一令牌ID）
- refresh_token（长TTL，7–30天）：
  - `sub/iss/iat/exp/jti`

## 配置项（`configs/config.d/auth.yaml`）
- `auth.tokenTTL`: `string`，如`30m`
- `auth.refreshTTL`: `string`，如`336h`（Go 时长格式）
- `auth.sessions.maxPerUser`: `int`，每用户最大活跃会话数（超出强制淘汰最旧）
- `auth.revocation.enabled`: `bool`，启用持久化撤销校验
- `auth.revocation.backend`: `string`，`mysql`（当前）、`redis`（后续可选）
- `auth.security.refreshPepper`: `string`，用于`refresh_token`哈希的服务端pepper（不提交原文令牌）

## 设备标识（`deviceId`）来源与规范
- 目的：用于会话分组与设备维度管理；不是安全凭证，不参与权限判定。
- 来源（客户端生成，服务端不推导）：
  - Web：首次登录生成`UUIDv4`并存于`localStorage`/Cookie，后续沿用。
  - 移动/桌面：使用系统或应用层生成的稳定随机ID（非设备指纹/非隐私硬件ID）。
  - 若未提供：服务端记录为空（`NULL`），功能不受影响。
- 规范：字符串长度`8–64`，推荐`UUID`；仅字母数字和`-`。
- 存储：`auth_sessions.device_id`可为空；仅用于查询/撤销的筛选维度。

## 数据库设计（MySQL，UTF8MB4，表格形式）
- 会话表：`auth_sessions`

| 列名 | 类型 | 允许空 | 默认值 | 索引 | 说明 |
| --- | --- | --- | --- | --- | --- |
| `id` | `BIGINT` | 否 | `AUTO_INCREMENT` | `PRIMARY KEY` | 主键 |
| `account_id` | `BIGINT` | 否 |  | `INDEX` | 账户ID |
| `jti` | `VARCHAR(128)` | 否 |  | `UNIQUE(uk_jti)` | refresh令牌ID |
| `token_hash` | `VARCHAR(191)` | 否 |  |  | refresh令牌哈希（含pepper） |
| `issued_at` | `DATETIME(3)` | 否 |  |  | 签发时间 |
| `expires_at` | `DATETIME(3)` | 否 |  | `INDEX` | 过期时间 |
| `rotated_from_jti` | `VARCHAR(128)` | 是 | `NULL` |  | 旋转来源JTI |
| `ua` | `VARCHAR(255)` | 是 | `NULL` |  | User-Agent |
| `ip` | `VARCHAR(64)` | 是 | `NULL` |  | 登录IP |
| `device_id` | `VARCHAR(128)` | 是 | `NULL` |  | 设备ID（可选） |
| `roles_snapshot` | `VARCHAR(512)` | 是 | `NULL` |  | 角色快照（逗号分隔） |
| `revoked` | `TINYINT(1)` | 否 | `0` | `INDEX` | 是否撤销 |
| `created_at` | `DATETIME(3)` | 否 | `CURRENT_TIMESTAMP(3)` |  | 创建时间 |
| `updated_at` | `DATETIME(3)` | 否 | `CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3)` |  | 更新时间 |

- 撤销表：`auth_revoked_tokens`

| 列名 | 类型 | 允许空 | 默认值 | 索引 | 说明 |
| --- | --- | --- | --- | --- | --- |
| `id` | `BIGINT` | 否 | `AUTO_INCREMENT` | `PRIMARY KEY` | 主键 |
| `jti` | `VARCHAR(128)` | 否 |  | `UNIQUE(uk_jti_type)` | 被撤销令牌ID |
| `token_type` | `ENUM('access','refresh')` | 否 |  |  | 令牌类型 |
| `account_id` | `BIGINT` | 是 | `NULL` |  | 所属账户（可选） |
| `expires_at` | `DATETIME(3)` | 否 |  | `INDEX` | 令牌原过期时间 |
| `reason` | `VARCHAR(128)` | 是 | `NULL` |  | 撤销原因 |
| `created_at` | `DATETIME(3)` | 否 | `CURRENT_TIMESTAMP(3)` |  | 写入时间 |

- 哈希建议：`token_hash = HEX(SHA2(CONCAT(:pepper, ':', :raw_refresh_token), 256))`

## 接口设计（`/api/v1/auth`）
- `POST /login`
  - 入参：`{ "username": string, "password": string, "deviceId"?: string }`
  - 返回：`{ "accessToken": string, "accessExpiresIn": int, "refreshToken": string, "refreshExpiresIn": int, "jti": string }`
  - 行为：
    - 校验密码 → 加载角色（逗号连接为快照）
    - 签发`access_token`；仅当账户含`admin`角色时，额外签发`refresh_token`
    - 对 `admin` 创建`auth_sessions`记录（写`token_hash/ua/ip/device_id/expires_at/issued_at/roles_snapshot`）
    - 执行配额：超限淘汰最旧活跃会话
- `POST /refresh`
  - 入参：Header `Authorization: Bearer <refresh_token>` 或 Cookie；可选`deviceId`；仅 `admin` 可用
  - 返回：同`/login`
  - 校验：
    - 解析`refresh_token`→ 取`jti/sub`
    - 查`auth_sessions.jti`存在、未撤销、未过期；校验`token_hash`匹配
    - 旋转：创建新会话，`rotated_from_jti=旧jti`，标记旧会话`revoked=true`
    - 使用旧会话的`roles_snapshot`签发新的`access_token`（不查询角色）
- `POST /logout`
  - 入参：Header `Authorization: Bearer <access_token>`
  - 返回：`{ "ok": true }`
  - 行为：将当前`access_token.jti`写入`auth_revoked_tokens`；并将对应`auth_sessions`（当前会话）标记`revoked=true`

## 中间件与校验流程
- 访问校验（业务接口）：
  - 解析`access_token`→ 验签 → 检查`auth_revoked_tokens`中是否存在`jti`（命中则拒绝）
  - 基于`roles`进行策略匹配（保持现有规则）
- 刷新校验：
  - 严格依赖`auth_sessions`与`token_hash`匹配；单次旋转，旧会话不可再用
  - 刷新成功后旧`jti`不可用；链路中断可通过`rotated_from_jti`追踪
- 撤销一致性与清理：
  - 所有撤销写入`auth_revoked_tokens`并设置`expires_at`
  - 定时任务清理过期的`auth_revoked_tokens`与`auth_sessions`（建议每小时/每日）

## 错误码与响应
- 401 未认证：令牌缺失/非法/过期；使用 access_token 调 /refresh 视为无效
- 403 无权限：角色不足
- 409 刷新冲突：旧会话已旋转或被撤销（仅针对 `admin` 刷新）
- 429 会话超限：超过`auth.sessions.maxPerUser`

## 安全要点
- 不存储任何令牌原文，仅存哈希；刷新校验使用常量时间比较。
- `jti`采用高熵UUID（或随机128bit），全局唯一；所有令牌均含`jti`。
- `refresh_token`泄露面保护：旋转+撤销旧`jti`；可选设备绑定（`device_id`）。
- 生产环境必须设置强`secret`与`refreshPepper`；最小权限与策略评审。
- 管理操作（角色授予/撤销、`logout_all`）需审计。

## 迁移与落地步骤
1. 创建`auth_sessions`与`auth_revoked_tokens`表（字段如上表）。
2. 登录时写入`roles_snapshot`（逗号分隔），刷新沿用该快照。
3. 扩展服务层：签发`access_token`从会话读取`roles_snapshot`；刷新实现单次旋转。
4. 中间件接入`jti`黑名单校验；新增定时清理任务；完善配置项。

## 对原始设计的修正
- 撤销存储优先用MySQL（当前栈中无Redis依赖），后续再抽象为可切换后端。
- 访问时校验`access_token.jti`会引入一次存储读：建议配合本地LRU负缓存降低频率。
- 去除角色即时生效：令牌中的`roles`为签发时的快照；角色变更需重新登录才能生效；`logout_all`仅撤销刷新会话，依赖短TTL使访问令牌自然过期。
