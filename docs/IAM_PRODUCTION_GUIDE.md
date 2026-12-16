# Kratos v3 生产级微服务 IAM + BFF 框架架构与源码指南

> 本文档对应当前仓库 `kratosv3-monorepo`，是一套对标 **gin-vue-admin（GVA）** 权限与菜单模型、基于 **Kratos v3 + Ent + Redis + Nacos + OpenTelemetry + Prometheus** 构建的通用生产级微服务脚手架，适用于 SaaS、ERP、CRM、电商后台、OA、WMS 等各类企业级中后台系统。

---

## 1. 整体架构全景

```mermaid
flowchart LR
    FE["Vue3 / React 前端管理后台"] -->|HTTP/JSON + JWT| BFF["app/bff (app.bff :8000)"]

    subgraph BFF_MW["BFF 网关洋葱中间件链"]
        direction TB
        M1["1. CORS Filter (跨域 & OPTIONS 预检)"]
        M2["2. Recovery / OTel Tracing / X-Trace-Id 响应头 / Prometheus Metrics"]
        M3["3. 密码安全访问日志 (AccessLog，随 Nacos log_level 热调级)"]
        M4["4. 全站 BBR 过载保护 + 鉴权前动态限流 (global/ip，防 XFF 伪造)"]
        M5["5. Nacos 动态开关 (维护模式 503 / 注册开关 403)"]
        M6["6. 白名单分流 -> JWT 验签 -> 远程 IAM CheckAuth -> Metadata 透传"]
        M7["7. 鉴权后动态限流 (scope: user) -> 写操作异步审计日志 (带 TraceID)"]
        M1 --> M2 --> M3 --> M4 --> M5 --> M6 --> M7
    end

    BFF -->|gRPC + P2C 负载均衡 + 熔断| IAM["app/iam (app.iam :9000)"]
    BFF -.->|可选 Redis 集群限流| REDIS[("Redis 7")]
    BFF -.->|服务发现 & 动态配置热更新| NACOS["Nacos (:8848 / :9848)"]
    IAM -.->|服务注册 & 心跳| NACOS

    IAM -->|Ent ORM + 连接池| MYSQL[("MySQL 8")]
    IAM -->|Cache-Aside 权限缓存 + 登录防爆破锁定| REDIS

    BFF -.->|OTLP :4317| JAEGER["Jaeger (:16686)"]
    IAM -.->|OTLP :4317| JAEGER
    PROM["Prometheus (:9090)"] -.->|抓取 :8000/metrics & :9100/metrics| BFF
    PROM -.->|抓取 :9100/metrics| IAM
```

### 职责边界设计原则

| 模块 | 定位 | 关键职责 |
| :--- | :--- | :--- |
| **`app/bff`** | 统一 HTTP API 网关 / BFF 聚合层 | 对外提供 RESTful API、CORS、`X-Trace-Id` 回传、脱敏访问日志、**双模式（单机内存 + Redis Lua 集群）两段式动态路由限流**、防代理头 IP 伪造、Nacos 业务热开关、JWT 验签、远程 `iam.CheckAuth`、跨服务身份与通用数据权限透传、写操作异步审计日志、`/healthz` & `/readyz` 探针。 |
| **`app/iam`** | 身份认证与权限中心（纯 gRPC） | 账号生命周期管理（软删除自动释放用户名唯一索引）、bcrypt 密码安全、**Redis 防分布式爆破账号锁定**、JWT 签发/刷新、**动态 RBAC（角色树 + 菜单树 + 按钮权限码 + API 资源）**、**生产防误操作护栏**（防自删自禁、超管保护、树形防环、删除前引用校验）、Redis 秒踢与权限缓存、通用数据权限合并、审计日志落库、`/healthz` & `/readyz` 真实依赖探针。无状态纯运行态，不在启动期执行 DDL/Seed。 |
| **`pkg/`** | Monorepo 共享底座 | 统一封装日志（`logx`）、可观测性（`otelx`）、Nacos 注册发现与 gRPC 拨号（`registry`）、Nacos 动态配置热更新容器（`configx`）、跨服务身份/数据权限透传（`auth`）、CORS / 脱敏访问日志 / `X-Trace-Id` / 双模式动态限流（`middleware`）。 |

---

## 2. 零硬编码配置体系（Bootstrap vs Nacos 动态配置）

本框架严格区分两类配置，所有参数均支持环境变量覆盖（`KRATOS_*` 或 YAML `${ENV:default}`）：

### 2.1 启动配置（Bootstrap，本地 YAML）

#### IAM：[app/iam/configs/config.yaml](file:///Users/sda1_hacker/Desktop/humbert/kratosv3-monorepo/app/iam/configs/config.yaml)（Schema：[conf.proto](file:///Users/sda1_hacker/Desktop/humbert/kratosv3-monorepo/app/iam/internal/conf/conf.proto)）
- `server.grpc`：监听地址与超时（多实例可用启动参数 `-addr 0.0.0.0:9011` 覆盖）
- `data.database`：`driver`、`source`、`debug`、`max_idle_conns`、`max_open_conns`、`conn_max_lifetime`（**无 `auto_migrate`/`auto_seed`**，严格兼容仅授权 DML 权限的生产数据库账号与多副本安全扩容）
- `data.redis`：`addr`、`password`、`db`、`read_timeout`、`write_timeout`、`cache_ttl`
- `registry.nacos`：`addr`、`port`、`namespace_id`、`group`、`timeout_ms`、`log_dir`、`cache_dir`、`log_level`
- `auth`：`jwt_secret`、`access_ttl`、`refresh_ttl`、**`login_max_failures`（默认 5 次）**、**`login_lock_duration`（默认 900s）**
- `observability`：`enabled`、`otlp_endpoint`、`sample_ratio`、`metrics_addr`（多实例可用 `-metrics-addr :9101` 覆盖）
- `log`：`level`、`format`（`text`/`json`）、`add_source`

#### BFF：[app/bff/configs/config.yaml](file:///Users/sda1_hacker/Desktop/humbert/kratosv3-monorepo/app/bff/configs/config.yaml)（Schema：[conf.proto](file:///Users/sda1_hacker/Desktop/humbert/kratosv3-monorepo/app/bff/internal/conf/conf.proto)）
- `server.http`：`addr`、`timeout`、**`trust_proxy`（默认 `false` 直取 `RemoteAddr` 防伪造 `X-Forwarded-For`；前置可信 Nginx/Ingress 时设为 `true`）**
- `server.cors`：跨域白名单、允许方法与请求头
- `data.redis`：可选 Redis 配置（`enabled: true` 时启用集群级分布式限流；关闭或 Redis 断连时自动降级为单机内存令牌桶，绝不阻塞启动）
- `registry.nacos`：含 `dynamic_data_id`（默认 `bff-dynamic.yaml`）
- `clients.iam`：`service_name`（默认 `app.iam`）与 gRPC 调用 `timeout`
- `auth`、`observability`、`log`：与 IAM 同构

### 2.2 Nacos 动态热更新配置（零重启即时生效）
在新建 Nacos 环境时，可直接复制 [deploy/nacos/bff-dynamic.yaml](file:///Users/sda1_hacker/Desktop/humbert/kratosv3-monorepo/deploy/nacos/bff-dynamic.yaml)（也在 [dynamic.go](file:///Users/sda1_hacker/Desktop/humbert/kratosv3-monorepo/app/bff/internal/conf/dynamic.go) 顶部注释中保留了完整副本），创建到：
- **Namespace**：`kratos`
- **Group**：`DEFAULT_GROUP`
- **Data ID**：`bff-dynamic.yaml`（必须带 `.yaml` 后缀）

```yaml
dynamic:
  maintenance_mode: false
  maintenance_message: "系统例行升级维护中，请 5 分钟后再试"
  allow_register: true
  log_level: "info"         # 运行期无锁热切 debug / info / warn / error
  rate_limit:
    enabled: true
    default_mode: "local"   # 全局默认模式："local"（单机防 OOM）或 "redis"（Redis+Lua 分布式集群）
    key_prefix: "app:rl"
    rules:
      # 1. 登录接口：按客户端 IP 隔离 + Redis 集群统一计数
      - operation: "/api.bff.v1.AuthService/Login"
        scope: "ip"
        mode: "redis"
        qps: 5
        burst: 10
      # 2. 注册接口：按客户端 IP 隔离 + 单机内存令牌桶
      - operation: "/api.bff.v1.AuthService/Register"
        scope: "ip"
        mode: "local"
        qps: 2
        burst: 5
      # 3. 登录后写接口：按已认证操作员 user_id 隔离（鉴权后生效）
      - operation: "/api.bff.v1.AuthService/CreateUser"
        scope: "user"
        mode: "local"
        qps: 5
        burst: 10
      # 4. 通配符兜底规则：未显式配置的接口统一按单 IP 限制 100 QPS
      - operation: "*"
        scope: "ip"
        qps: 100
        burst: 200
```

**热更新联动机制**（见 `app/bff/cmd/bff/main.go`）：
1. `levelCtrl.Set(next.LogLevel)` → 修改标准库 `slog.LevelVar`，全站访问日志与业务日志级别零重启切换；
2. `rateLimitMgr.Update(next.RateLimit)` → 通过 `atomic.Pointer` 无锁替换整张路由限流规则表，新增/删除任意接口限流或切换 `local`/`redis` 模式零重启即时生效；
3. `dynamicSwitchMiddleware` 每次请求无锁读取 `dyn.Get()`，实现维护模式（503）与注册开关（403）秒级切换。

---

## 3. 对标 gin-vue-admin 的 5 表权限模型与安全护栏

位于 `app/iam/internal/data/ent/schema/`，采用 Ent ORM 管理：

| Ent Schema | 对标 GVA 表 | 核心设计亮点 |
| :--- | :--- | :--- |
| **`user.go`** | `SysUser` | 软删除（`deleted_at`，删除时自动归档用户名 `name__del_<ts>` 释放唯一索引）、个人资料、`default_role_id`（多角色切换）、`token_version`（登出/禁用/改密/删号递增秒踢）。 |
| **`role.go`** | `SysAuthority` | 角色树（`parent_id`）、默认首页（`default_router`）、**通用数据权限范围**（`data_scope`: `ALL`/`CUSTOM`/`SELF` + `scope_ids` JSON 数组），关联 `users` / `menus` / `apis`。 |
| **`menu.go`** | `SysBaseMenu` + `MenuBtn` | 三合一树形结构（`1-目录 / 2-菜单页面 / 3-按钮`），前端 Vue Router 路由字段与按钮权限码（`perms_code`）统一管理。 |
| **`api.go`** | `SysApi` | 以 **Kratos Operation**（如 `/api.bff.v1.AuthService/DeleteUser`）为唯一鉴权键，附带 `group`/`method`/`path`/`description` 供前端分组勾选。 |
| **`operation_log.go`** | `SysOperationRecord` | 记录写操作人、接口、客户端 IP、状态码、耗时、错误摘要与 **`trace_id`**（直达 Jaeger）。 |

### 3.1 内置生产安全防呆护栏（`app/iam/internal/biz/iam.go`）
1. **防自删/自禁**：禁止当前登录的管理员误删或误禁用自己的账号；
2. **超级管理员兜底保护**：禁止删除或禁用内置 `super_admin` 角色；禁止删除或禁用系统中**最后一名启用中的超级管理员账号**，彻底杜绝把系统锁死；
3. **树形结构防环**：更新角色或菜单的 `parent_id` 时，通过 `wouldCreateCycle` 沿祖先链校验，严禁将节点挂到自身或自己的子孙节点下；
4. **删除前引用完整性校验**：角色下仍有子角色或仍绑定有效用户时拒绝删除；菜单下仍有子菜单或按钮权限点时拒绝删除，防止产生孤儿数据；
5. **登录防分布式爆破锁定**：即使攻击者使用代理池绕过单 IP 限流，单账号连续输错 `login_max_failures` 次（默认 5 次）密码后，Redis 立即写入 `iam:login:lock:{username}` 锁定 15 分钟返回 `429 ACCOUNT_LOCKED`；登录成功或管理员重置密码后自动解除锁定。

### 3.2 Redis Cache-Aside 缓存与精准失效策略
| Redis Key | 存储内容 | 主动淘汰时机 |
| :--- | :--- | :--- |
| `iam:user:ver:{uid}` | 当前 `token_version`（禁用/软删返回 `-1` 触发秒踢） | 登出、禁用用户、软删用户、改密/重置密码 |
| `iam:user:roles:{uid}` | 用户关联角色 JSON（含 `status`/`data_scope`/`scope_ids`） | 分配用户角色、编辑/删除角色（同步清理该角色所有关联用户） |
| `iam:role:ops:{roleID}` | 角色授权的后端 `Operation` 集合（空权限写入 `__EMPTY__` 防缓存穿透） | 给角色重新分配 API、删除角色、删除 API |
| `iam:login:fail:{user}` / `iam:login:lock:{user}` | 连续失败计数 / 账号锁定标记 | 登录成功、管理员重置密码、TTL 自然到期 |

### 3.3 多角色通用数据权限合并与跨服务透传
1. `mergeDataScope` 按 **`ALL > CUSTOM（多角色 scope_ids 并集去重）> SELF`** 合并权限；
2. BFF 在 `CheckAuth` 通过后，通过 `pkg/auth.WithOperator` 写入 `x-md-global-user-id`、`x-md-global-username`、`x-md-global-roles`、`x-md-global-data-scope`、`x-md-global-scope-ids`；
3. 任意下游业务微服务（如订单、商品、库存、审批等）只需一行 `op, ok := auth.OperatorFromContext(ctx)`，即可直接获取当前操作员身份与数据范围（可按业务映射为部门 ID、租户 ID、门店 ID 或仓库 ID）。

---

## 4. 一次完整 HTTP 请求的全链路拆解

以管理员调用 `DELETE /v1/system/users/5` 为例：
1. **CORS Filter**（`pkg/middleware/cors.go`）：校验 `Origin`，放行预检 `OPTIONS`。
2. **Recovery + OTel Tracing + `X-Trace-Id` 响应头**：生成/继承 W3C `TraceID`，并立即写入 HTTP 响应头 `X-Trace-Id`（无论成功还是 401/403/429/500 均可见）。
3. **Prometheus Metrics + 脱敏访问日志（`AccessLogMiddleware`）**：统计 QPS/状态码/延迟直方图，记录不含请求体密码的结构化访问日志（自动携带 `trace_id`，受 Nacos `log_level` 实时控制）。
4. **全站 BBR + 鉴权前动态限流（`PreAuthMiddleware`）**：按 `trust_proxy` 安全提取客户端 IP，执行 Nacos 中所有 `global`/`ip` 规则（支持单机内存防 OOM 与 Redis+Lua 集群双模式）。
5. **Nacos 动态开关（`dynamicSwitchMiddleware`）**：检查维护模式（503）与注册开关（403）。
6. **白名单分流 → JWT 验签 → 远程 `iam.CheckAuth` → Metadata 透传**：走 Nacos 服务发现 + P2C 负载均衡 + 客户端熔断调用 IAM，放行后注入 `Operator`（含通用数据权限）。
7. **鉴权后动态限流（`PostAuthMiddleware`）**：执行 Nacos 中所有 `scope: "user"` 规则，按 `user_id` 隔离配额。
8. **写操作异步审计日志（`auditLogMiddleware`）**：对 `POST`/`PUT`/`PATCH`/`DELETE` 通过容量 128 的有界信号量 + 独立 2s 超时上下文异步上报 `iam.CreateOperationLog`（含耗时、状态码、错误摘要与 `trace_id`），绝不阻塞主业务。
9. **BFF Service → IAM gRPC（带 `AccessLogMiddleware` + `mdmw.Server()`）→ IAM Biz（含安全护栏）→ IAM Data（Ent + Redis）**。

---

## 5. K8s 存活探针与就绪探针设计

| 服务 | 存活探针（Liveness） | 就绪探针（Readiness，真实依赖探测） | 指标端点 |
| :--- | :--- | :--- | :--- |
| **`app.bff` (:8000)** | `GET /healthz`（确认进程存活） | `GET /readyz`（实时检查 Nacos 中 `app.iam` 存在健康实例 + 若启用 Redis 则 Ping Redis，异常返回 `503`） | `GET /metrics` |
| **`app.iam` (:9100)** | `GET /healthz`（确认进程存活） | `GET /readyz`（实时 Ping MySQL + Redis，任一断连返回 `503`；运维端口独立监听不注册到 Nacos 且退出时优雅关闭） | `GET /metrics` |

---

## 6. 源码导读地图（按推荐阅读顺序）

1. **共享底座 `pkg/`**
   - `pkg/logx/logger.go`：配置驱动日志 + `LevelController` 动态调级 + TraceID 自动提取
   - `pkg/otelx/otel.go`：OpenTelemetry Tracing + Prometheus Metrics 统一初始化
   - `pkg/registry/nacos.go` & `pkg/registry/grpc.go`：Nacos 注册/发现、全局 P2C 负载均衡、标准 gRPC 拨号（熔断 + 超时 + 元数据透传）
   - `pkg/configx/nacos.go`：官方 Kratos Nacos Config 接入 + 泛型 `DynamicHolder[T]`（带 `onChange` 回调）
   - `pkg/auth/jwt.go` & `pkg/auth/operator.go`：JWT 双 Token 与跨服务 `Operator`（含通用数据权限）透传
   - `pkg/middleware/cors.go`、`logging.go`、`ratelimit.go`：CORS、脱敏访问日志、`X-Trace-Id` 响应头、双模式动态路由限流器
2. **契约定义 `api/`**
   - `api/iam/v1/iam.proto` & `api/iam/v1/error_reason.proto`：IAM 全量 7 组 gRPC 契约与错误码
   - `api/bff/v1/auth.proto`：对外 REST HTTP 路由映射（已自动生成 `openapi.yaml`）
3. **IAM 核心服务 `app/iam/`**
   - `deploy/sql/001_iam_schema.sql` & `002_iam_seed.sql`：100% 幂等的版本化静态建表与基础数据初始化脚本（分布式多副本安全，禁止业务进程启动期自动 DDL/Seed）
   - `app/iam/internal/data/ent/schema/*.go`：5 张生产表 Ent Schema 定义
   - `app/iam/internal/data/data.go`：连接池、`/readyz` 真实依赖探活函数
   - `app/iam/internal/data/iam.go`：Ent 查询 + 软删除用户名归档 + Redis Cache-Aside + 登录锁定计数 + 精准缓存淘汰
   - `app/iam/internal/biz/iam.go`：全部领域实体（含详细字段注释）、安全防呆护栏、菜单/角色树构建、`mergeDataScope`、`CheckAuth`
   - `app/iam/internal/service/iam.go` & `server/grpc.go` & `cmd/iam/main.go`
4. **BFF 网关服务 `app/bff/`**
   - `app/bff/internal/conf/dynamic.go` & `deploy/nacos/bff-dynamic.yaml`：Nacos 动态配置结构与完整模板
   - `app/bff/internal/data/data.go`：Nacos 发现、IAM 客户端、可选 Redis、`/readyz` 探测
   - `app/bff/internal/server/http.go` & `service/auth.go` & `cmd/bff/main.go`

---

## 7. 本地启动、联调与常用命令

### 7.1 初始化数据库与启动依赖中间件（MySQL SQL + Nacos + Redis + Jaeger + Prometheus）
1. 先在 MySQL 中创建数据库 `kratos_base`，并执行版本化幂等 SQL（仅需执行一次，重复执行也完全安全）：

```bash
mysql -u root -p123456 -e "CREATE DATABASE IF NOT EXISTS kratos_base DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p123456 kratos_base < deploy/sql/001_iam_schema.sql
mysql -u root -p123456 kratos_base < deploy/sql/002_iam_seed.sql
```

> **为什么用静态 SQL 而不是服务启动自动建表/Seed？**
> 在分布式多副本（K8s）环境下，多实例并发启动执行 `ALTER TABLE` 与 `Check-Then-Insert` 会引发 DDL 锁冲突与重复脏数据，且生产 DBA 通常只授予业务账号 DML 权限（禁止 DDL）。通过 `deploy/sql/` 静态脚本（配合 `CREATE TABLE IF NOT EXISTS`、固定系统 ID 与 `INSERT IGNORE`），可由人工、CI/CD 或 K8s Pre-Install Job 安全执行。

2. 一键拉起其余基础中间件：

```bash
docker compose -f deploy/docker-compose.yaml up -d
```
- Nacos 控制台：`http://localhost:8848/nacos`（在命名空间 `kratos`、`DEFAULT_GROUP` 下导入 `deploy/nacos/bff-dynamic.yaml`）
- Jaeger UI：`http://localhost:16686`
- Prometheus UI：`http://localhost:9090`

### 7.2 启动 IAM 与 BFF 服务

```bash
# 终端 1：启动 IAM（纯无状态启动，不执行 DDL/Seed）
go run ./app/iam/cmd/iam -conf ./app/iam/configs

# （可选）终端 2：启动第 2 个 IAM 实例演示 Nacos 多实例 P2C 负载均衡（完全无启动竞争！）
go run ./app/iam/cmd/iam -conf ./app/iam/configs -addr 0.0.0.0:9011 -metrics-addr :9101

# 终端 3：启动 BFF 网关（:8000）
go run ./app/bff/cmd/bff -conf ./app/bff/configs
```

### 7.3 核心接口与探针联调示例（curl）

```bash
# 1. 存活探针与真实就绪探针
curl -s http://127.0.0.1:8000/healthz
curl -s http://127.0.0.1:8000/readyz
curl -s http://127.0.0.1:9100/readyz

# 2. 使用 002_iam_seed.sql 预置的默认管理员登录（首次登录后请立即修改密码；加 -i 可查看 X-Trace-Id 响应头）
TOKEN=$(curl -s -X POST http://127.0.0.1:8000/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"Admin@123456"}' | jq -r '.tokens.accessToken')

# 3. 获取当前用户完整信息（个人资料 + 前端动态路由树 + 按钮 perms_codes + API 集合）
curl -s http://127.0.0.1:8000/v1/users/me -H "Authorization: Bearer $TOKEN" | jq

# 4. 单独获取当前用户 Vue3 动态菜单树与按钮权限码
curl -s http://127.0.0.1:8000/v1/menus/my -H "Authorization: Bearer $TOKEN" | jq

# 5. 查询系统角色树 / 菜单树 / API 资源 / 异步操作审计日志（带 trace_id）
curl -s http://127.0.0.1:8000/v1/system/roles -H "Authorization: Bearer $TOKEN" | jq
curl -s http://127.0.0.1:8000/v1/system/menus/tree -H "Authorization: Bearer $TOKEN" | jq
curl -s "http://127.0.0.1:8000/v1/system/apis?page=1&page_size=50" -H "Authorization: Bearer $TOKEN" | jq
curl -s "http://127.0.0.1:8000/v1/system/operation-logs?page=1&page_size=10" -H "Authorization: Bearer $TOKEN" | jq
```

### 7.4 单元测试与代码生成速查

```bash
# 运行全仓单元测试
go test -v ./...

# 修改 api/**/*.proto 后重新生成 PB + HTTP/gRPC 代码与 openapi.yaml
make api

# 修改各服务 conf.proto 后重新生成配置结构体
cd app/iam && make config
cd app/bff && make config

# 修改 Ent Schema 后重新生成 ORM 代码
go generate ./app/iam/internal/data/ent

# 修改 Wire 依赖注入后重新生成 wire_gen.go
wire ./app/iam/cmd/iam ./app/bff/cmd/bff
```

---

## 8. Vue 3 + Arco Design Vue + Kami 前端基座（`view/`）

仓库内置完整前端工程 `view/`（详细目录与扩展规范见 `view/README.md`），与后端 BFF + IAM 100% 联调闭环：

- **视觉体系（Kami · 紙 × Arco Design Vue）**：`view/src/styles/kami-tokens.css` 与 `arco-kami.css` 将 Arco 主色统一覆写为墨蓝 `#1B365D`，底色采用羊皮纸 `#f5f4ed` 与象牙白 `#faf9f5`，表格采用极细水平线与充足行高、零竖向网格噪点。
- **单飞无感 Token 刷新与链路报错透出**：`view/src/utils/request.ts` 在遇到 401（且非 `TOKEN_REVOKED` 秒踢）时自动通过队列单飞调用 `POST /v1/auth/refresh` 换新并重试原请求；遇到 4xx/5xx 自动读取后端 `X-Trace-Id` 响应头并附在错误提示中。
- **GVA 风格动态路由与按钮指令**：`view/src/router/dynamic.ts` 基于 Vite `import.meta.glob` 自动将 `GET /v1/users/me` 返回的菜单树挂载为懒加载子路由；`v-permission` 指令依据 `permsCodes` 自动裁剪无权限按钮。
- **全量页面闭环**：登录/注册、工作台、个人中心（角色切换/改密）、用户管理、角色管理（含父子角色树、通用数据权限范围、菜单树 + 分组 API 权限双标签抽屉）、动态菜单管理、API 资源管理、操作审计日志（支持 TraceID 复制与一键跳转 Jaeger）。

```bash
cd view
npm install
npm run dev      # 本地开发 http://localhost:5173（自动代理 /api -> 127.0.0.1:8000）
npm run build    # vue-tsc 严格类型检查 + Vite 生产构建
```
