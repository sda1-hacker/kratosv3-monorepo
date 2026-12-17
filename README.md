# Kratos v3 生产级全栈微服务底座（Go + Vue 3 + Arco Design Vue）

> 一套**通用、领域无关**的企业级中后台 **Monorepo 生产级全栈基座**（可直接作为 SaaS、ERP、CRM、电商后台、OA、WMS 等任意业务系统的底层底座）：
> - **后端**：Go **Kratos v3** + **Ent ORM** + **Redis Cache-Aside** + **Nacos**（服务发现 & 动态配置热更新）+ **OpenTelemetry** + **Prometheus**；
> - **权限模型**：对标 **gin-vue-admin（GVA）**，支持用户软删除归档、组织部门树、父子角色树、动态菜单/按钮权限码（`perms_code`）、以 Kratos `Operation` 为鉴权键的后端 API RBAC、5 档企业级数据权限（`ALL`/`DEPT_AND_CHILD`/`DEPT`/`CUSTOM`/`SELF`）跨服务透传、Redis 秒踢与防爆破锁定、异步操作审计日志；
> - **前端**：**Vue 3 + TypeScript + Pinia + Vue Router + Arco Design Vue**，采用 **Kami · 紙** 温润羊皮纸（`#f5f4ed`）+ 墨蓝（`#1B365D`）视觉体系，内置单飞无感 Token 刷新、动态路由挂载、`v-permission` 按钮指令与多标签页 `TagsView`。

---

## 目录

- [1. 整体架构](#1-整体架构)
- [2. 核心技术栈与版本清单](#2-核心技术栈与版本清单)
- [3. 目录结构](#3-目录结构)
- [4. 快速上手与本地运行](#4-快速上手与本地运行)
- [5. 生产部署与上线检查清单](#5-生产部署与上线检查清单)
- [6. 后续业务扩展指南](#6-后续业务扩展指南)
- [7. 常用研发命令与进阶文档](#7-常用研发命令与进阶文档)

---

## 1. 整体架构

### 1.1 系统全景图

```mermaid
flowchart LR
    USER["浏览器 / Vue3 前端 (view/ :5173 or Nginx :80)"] -->|HTTP/JSON + Bearer JWT| BFF["app/bff 统一网关 (app.bff :8000)"]

    subgraph BFF_CHAIN["BFF 中间件洋葱链"]
        direction TB
        C1["1. CORS Filter (自动暴露 X-Trace-Id)"]
        C2["2. Recovery / OTel Tracing / X-Trace-Id 响应头"]
        C3["3. Prometheus Metrics + 密码脱敏 AccessLog"]
        C4["4. 全站 BBR + 鉴权前动态限流 (global/ip，支持 local/redis)"]
        C5["5. Nacos 动态开关 (维护模式 503 / 注册开关 403)"]
        C6["6. 白名单分流 -> JWT 验签 -> 远程 IAM CheckAuth -> Global Metadata 透传"]
        C7["7. 鉴权后动态限流 (scope: user) -> 写操作有界异步审计日志"]
        C1 --> C2 --> C3 --> C4 --> C5 --> C6 --> C7
    end

    BFF -->|gRPC + P2C 负载均衡 + 客户端熔断| IAM["app/iam 权限中心 (app.iam :9000)"]
    BFF -.->|未来扩展：gRPC + 身份/数据权限自动透传| BIZ["app/order 等业务微服务"]
    BFF -.->|可选：Redis+Lua 分布式限流| REDIS[("Redis 7")]
    BFF -.->|服务发现 & 动态配置热更新| NACOS["Nacos (:8848 / :9848)"]
    IAM -.->|服务注册 & 心跳| NACOS

    IAM -->|Ent ORM + 连接池| MYSQL[("MySQL 8")]
    IAM -->|Cache-Aside 权限缓存 + 秒踢 + 防爆破锁定| REDIS

    BFF -.->|OTLP gRPC :4317| JAEGER["Jaeger (:16686)"]
    IAM -.->|OTLP gRPC :4317| JAEGER
    PROM["Prometheus (:9090)"] -.->|抓取 :8000/metrics & :9100/metrics| BFF
    PROM -.->|抓取 :9100/metrics| IAM
```

### 1.2 核心设计特性

| 维度 | 实现方案 | 核心价值 |
| :--- | :--- | :--- |
| **认证与秒踢** | HS256 双令牌（Access 2h / Refresh 7d）+ 4 位数字图形验证码（Redis `GETDEL` 一次性消费，可配置开关）+ Redis `token_version` + 前端单飞无感续期 | 防脚本撞库/注册，登出、禁用、改密、删号毫秒级全端踢下线；正常使用无感续期 |
| **动态 RBAC** | 6 核心实体表（`users` / `departments` / `roles` / `menus` / `apis` / `operation_logs`）+ 3 关联表 + Redis Cache-Aside | 后台勾选角色菜单/API 即刻生效，零硬编码、零重启 |
| **企业数据权限** | 支持 `ALL` / `DEPT_AND_CHILD` / `DEPT` / `CUSTOM`（树形勾选部门）/ `SELF` 5 档，全链路 Redis 缓存展开并经 `x-md-global-*` 透传 `DeptID` + `DataScope` + `ScopeIDs` | IAM 自身（用户/部门/审计日志）与下游业务微服务（`app/todo` 等）全链路按部门分级隔离；普通员工建单自动回填所属 `DeptID`，上级主管立即可见 |
| **双模式热限流** | 全站 BBR + Nacos 规则表（`global`/`ip`/`user` 维度 × `local` 单机防 OOM / `redis` Lua 集群） | 任意接口零改代码热增删限流，Redis 断连平滑降级，默认防 `X-Forwarded-For` 伪造 |
| **生产安全护栏** | 防自删/自禁/自我改角色、防非超管越权操作或授予超权角色、防删禁/裁剪内置超管与移除最后一名超管、角色/菜单/部门树防环与启停约束、删除前引用校验、账号防爆破锁定、软删除用户名归档 | 杜绝误操作锁死系统、水平/垂直越权提权、孤儿数据、分布式爆破与唯一索引冲突 |
| **分布式初始化** | 100% 幂等静态 SQL（`deploy/sql/`），业务进程启动期**绝不**执行 DDL / Seed | 天然兼容最小 DML 权限 DB 账号与 K8s 多副本并发扩容 |
| **全链路可观测** | OpenTelemetry + Jaeger + Prometheus + 密码脱敏 AccessLog + 响应头 `X-Trace-Id` + 异步审计表 | 前端报错即可带出 TraceID，1 秒定位跨服务调用链与审计记录 |

---

## 2. 核心技术栈与版本清单

### 2.1 后端（Go Monorepo）

| 组件 / 依赖 | 版本 | 用途 |
| :--- | :--- | :--- |
| **Go** | `1.27.1` | 后端开发语言 |
| **Kratos** | `v3.0.0` | 微服务核心框架（HTTP/gRPC 传输、中间件、配置、BBR 限流、熔断、P2C 负载均衡） |
| **Ent ORM** | `v0.14.6` | 强类型图谱式 ORM（代码生成、关联查询） |
| **Google Wire** | `v0.6.0` | 编译期依赖注入 |
| **Buf** | `v2` | Protobuf 契约编译与 OpenAPI 3.0 文档生成 |
| **go-redis** | `v9.24.1` | Redis Cache-Aside 缓存（含部门树/用户部门）、一次性验证码、账号锁定与 Lua 分布式令牌桶 |
| **base64Captcha** | `v1.3.8` | 登录/注册 4 位纯数字图形验证码生成（配合 Redis `GETDEL` 适配多副本集群） |
| **Nacos Registry / Config** | `nacos-sdk-go/v2 v2.3.5` / `v1.1.6` | Kratos 官方插件对接 Nacos 服务注册发现与动态配置热更新 |
| **OpenTelemetry / Prometheus** | `otel v1.48.0` / `client_golang v1.25.0` | 分布式链路追踪与指标监控 |
| **MySQL Driver** | `v1.10.0` | MySQL 8 连接与连接池 |

### 2.2 前端（`view/`）

| 组件 / 依赖 | 版本 | 用途 |
| :--- | :--- | :--- |
| **Node.js** | `>= 22.18.0 / >= 24.12.0` | 构建运行时（Dockerfile 使用 `node:24-alpine`） |
| **Vue** | `3.5.47` | 前端核心框架（`<script setup>` Composition API） |
| **TypeScript** | `~6.0.0` | 强类型契约校验（开启 `noUncheckedIndexedAccess`） |
| **Vite** | `8.4.2` | 极速开发服务与生产分包构建 |
| **Arco Design Vue** | `2.59.0` | 企业级 UI 组件库（深度定制 Kami 墨蓝/羊皮纸主题） |
| **Pinia / Vue Router** | `4.1.0` / `5.6.1` | 状态管理与动态路由引擎 |
| **Axios** | `1.22.0` | HTTP 拦截器、单飞 Token 刷新与 `X-Trace-Id` 捕获 |

### 2.3 基础中间件（`deploy/docker-compose.yaml`）

| 中间件 | 镜像版本 | 默认端口 |
| :--- | :--- | :--- |
| **Nacos** | `nacos/nacos-server:v2.4.3` | `8848`（HTTP/控制台）/ `9848`（gRPC） |
| **Redis** | `redis:7-alpine` | `6379` |
| **Jaeger** | `jaegertracing/all-in-one:1.62.0` | `16686`（Web UI）/ `4317`（OTLP gRPC） |
| **Prometheus** | `prom/prometheus:v2.54.1` | `9090` |
| **Nginx（前端生产）** | `nginx:1.27-alpine` | `80` |
| **MySQL** | `8.0+`（需自行准备或接入云 RDS） | `3306` |

---

## 3. 目录结构

```text
kratosv3-monorepo/
├── api/                         # 全仓 Protobuf 契约与生成代码（单一事实来源）
│   ├── bff/v1/                  # 对外 REST HTTP 路由定义（auth.proto / todo.proto）
│   ├── iam/v1/                  # IAM 内部 gRPC 契约与错误码
│   └── todo/v1/                 # Todo 黄金模板服务 gRPC 契约与错误码
├── app/
│   ├── bff/                     # HTTP 统一网关 / BFF 聚合层（:8000）
│   │   ├── cmd/bff/             # 入口 main.go 与 Wire 装配
│   │   ├── configs/config.yaml  # BFF 启动配置（支持环境变量覆盖）
│   │   ├── internal/            # conf(含 dynamic.go) / data / server / service
│   │   └── Dockerfile           # 多阶段非 root 生产镜像
│   ├── iam/                     # 身份认证与动态权限中心（gRPC :9000 / 运维 :9100）
│   │   ├── cmd/iam/             # 入口 main.go 与 Wire 装配
│   │   ├── configs/config.yaml  # IAM 启动配置
│   │   ├── internal/            # biz / conf / data(含 Ent) / server / service
│   │   └── Dockerfile           # 多阶段非 root 生产镜像
│   └── todo/                    # ★ 黄金模板业务微服务（gRPC :9002 / 运维 :9102，可直接复制改名开发新业务！）
│       ├── cmd/todo/            # 完整装配 logx / otelx / Nacos / /readyz 优雅启停
│       ├── configs/config.yaml  # 零硬编码配置模板
│       ├── internal/            # biz(含单测) / conf / data(Ent + 通用数据权限过滤) / server / service
│       └── Dockerfile           # 多阶段非 root 生产镜像
├── pkg/                         # Monorepo 共享基础底座
│   ├── auth/                    # JWT 双令牌签发校验 + 跨服务 Operator/数据权限透传
│   ├── configx/                 # Nacos 动态配置监听与无锁泛型 DynamicHolder[T]
│   ├── logx/                    # 配置驱动 slog + OTel TraceID 注入 + 无锁热调级
│   ├── middleware/              # CORS(暴露 X-Trace-Id) / 脱敏访问日志 / 双模式动态限流
│   ├── otelx/                   # OpenTelemetry Tracing + Prometheus Metrics 初始化
│   └── registry/                # Nacos 注册发现 + P2C 负载均衡 + 标准 gRPC 拨号
├── view/                        # Vue 3 + TypeScript + Arco Design Vue + Kami 前端
│   ├── src/                     # api / directives / layout / router / stores / styles / types / utils / views
│   ├── nginx.conf               # SPA History 回退 + /v1/ 反向代理配置
│   ├── Dockerfile               # Node 构建 + Nginx 托管多阶段镜像
│   └── README.md                # 前端专属结构与维护文档
├── deploy/
│   ├── docker-compose.yaml      # 本地一键启动 Nacos / Redis / Jaeger / Prometheus
│   ├── prometheus.yml           # Prometheus 抓取配置
│   ├── nacos/bff-dynamic.yaml   # 新环境可直接导入的 Nacos 动态配置完整模板
│   └── sql/
│       ├── 001_iam_schema.sql   # 100% 幂等建表 SQL（9 张表，含组织部门）
│       ├── 002_iam_seed.sql     # 100% 幂等种子数据（默认 admin / Admin@123456）
│       └── 003_todo_schema.sql  # Todo 模板建表与 API 权限注册示例 SQL
├── docs/
│   └── IAM_PRODUCTION_GUIDE.md  # 深度架构原理与源码导读手册
├── Makefile                     # 全仓统一研发/构建/镜像命令
├── openapi.yaml                 # Buf 自动生成的 OpenAPI 3.0 接口文档
└── README.md                    # 本总手册
```

---

## 4. 快速上手与本地运行

### 第 1 步：初始化 MySQL 数据库与种子数据
建库并执行 100% 幂等的静态 SQL（重复执行安全无副作用）：

```bash
mysql -u root -p123456 -e "CREATE DATABASE IF NOT EXISTS kratos_base DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p123456 kratos_base < deploy/sql/001_iam_schema.sql
mysql -u root -p123456 kratos_base < deploy/sql/002_iam_seed.sql
```

> 默认超级管理员账号：**`admin`** / 初始密码：**`Admin@123456`**（生产环境首次登录后务必立即在「个人中心」修改密码）。

### 第 2 步：启动基础中间件并导入 Nacos 动态配置
```bash
docker compose -f deploy/docker-compose.yaml up -d
```
打开 Nacos 控制台 `http://localhost:8848/nacos`：
1. 新建命名空间 ID：`kratos`（对应 `config.yaml` 中 `registry.nacos.namespace_id`）；
2. 在命名空间 `kratos`、分组 `DEFAULT_GROUP` 下新建配置：
   - **Data ID**：`bff-dynamic.yaml`（必须带 `.yaml` 后缀）
   - **配置格式**：YAML
   - **内容**：直接复制 [`deploy/nacos/bff-dynamic.yaml`](./deploy/nacos/bff-dynamic.yaml)

### 第 3 步：启动后端微服务（支持多实例演示负载均衡）
```bash
# 终端 1：启动 IAM 主实例（gRPC :9000，运维/指标 :9100）
go run ./app/iam/cmd/iam -conf ./app/iam/configs

# （可选）终端 2：启动第 2 个 IAM 实例演示 Nacos 多实例 P2C 负载均衡
go run ./app/iam/cmd/iam -conf ./app/iam/configs -addr 0.0.0.0:9011 -metrics-addr :9101

# 终端 3：启动 BFF 统一网关（HTTP :8000）
go run ./app/bff/cmd/bff -conf ./app/bff/configs
```

### 第 4 步：启动 Vue 3 前端管理台
```bash
cd view
npm install
npm run dev
```
访问 `http://localhost:5173`（开发代理自动将 `/api/*` 转发至 `http://127.0.0.1:8000`），点击登录页「一键填入」即可使用 `admin / Admin@123456` 进入工作台！

### 可观测性与探针地址
- **BFF 探针与指标**：`http://127.0.0.1:8000/healthz` | `/readyz` | `/metrics`
- **IAM 探针与指标**：`http://127.0.0.1:9100/healthz` | `/readyz` | `/metrics`
- **Jaeger 链路追踪**：`http://localhost:16686`
- **Prometheus 监控**：`http://localhost:9090`

---

## 5. 生产部署与上线检查清单

### 5.1 构建生产 Docker 镜像
全部使用多阶段静态构建 + 非 root 运行（前端含 Nginx SPA History 回退与 `/v1/` 反代）：

```bash
make docker-iam VERSION=v1.0.0   # 构建 kratos-iam:v1.0.0
make docker-bff VERSION=v1.0.0   # 构建 kratos-bff:v1.0.0
make docker-view VERSION=v1.0.0  # 构建 kratos-view:v1.0.0
```

### 5.2 Kubernetes 探针推荐配置

| 服务 | Liveness 存活探针 | Readiness 就绪探针（真实依赖检测） |
| :--- | :--- | :--- |
| **`app-iam`** | `HTTP GET :9100/healthz` | `HTTP GET :9100/readyz`（实时 Ping MySQL + Redis，异常返回 `503`） |
| **`app-bff`** | `HTTP GET :8000/healthz` | `HTTP GET :8000/readyz`（检测 Nacos 中存在健康 IAM 实例 + 可选 Redis） |
| **`app-view`** | `HTTP GET :80/healthz` | `HTTP GET :80/healthz` |

### 5.3 上线前必须核对的安全配置（通过环境变量 / K8s Secret 注入，无需改代码）
1. **替换全部默认密钥与凭据**：覆盖 `JWT_SECRET`、`DATABASE_SOURCE`（使用仅授予 DML 权限的 MySQL 账号）、`REDIS_PASSWORD`；首次登录后修改 `admin` 密码。
2. **反代与真实 IP**：Nginx/Ingress 终结 HTTPS 且覆写 `X-Forwarded-For` 后，将 BFF 配置 `server.http.trust_proxy` 设为 `true`；若直接暴露则务必保持 `false` 防止伪造 IP 绕过限流。
3. **日志与采样率**：生产建议将 `log.format` 改为 `"json"`（方便 ELK/Loki 采集），高流量场景将 `observability.sample_ratio` 调为 `0.1`（如遇故障可通过 Nacos 秒级把 `log_level` 切到 `debug`）。
4. **内网隔离与 Nacos 鉴权**：生产开启 Nacos 鉴权，`app-iam`（`:9000` / `:9100`）仅在内网可见，严禁暴露到公网。

---

## 6. 后续业务扩展指南

这套底座的最大价值在于：**未来新增任意业务服务与页面（无论是电商订单、ERP 库存、CRM 客户还是 OA 审批），都可以零侵入复用整套认证、动态 RBAC、通用数据权限透传、限流、审计与链路追踪能力**。

### 6.1 方式一（强烈推荐）：直接复制 `app/todo` 黄金模板微服务

仓库内置了完整的生产级模板微服务 **`app/todo`**（已集成 Nacos 注册、Ent 连接池、`/readyz` 探针、`pkg/logx`、`pkg/otelx`、脱敏访问日志、通用 `DataScope`/`ScopeIDs` 数据权限自动过滤、单测与 Dockerfile），并且已经在 `app/bff` 中打通了完整调用链路。

以新增一个 **订单微服务 `app/order`** 为例，只需 **5 步** 即可开跑：

1. **复制模板目录与契约**：
   ```bash
   cp -r app/todo app/order
   mv app/order/cmd/todo app/order/cmd/order
   cp -r api/todo api/order
   cp api/bff/v1/todo.proto api/bff/v1/order.proto
   ```
2. **全局替换服务标识并分配端口**：
   - 将 `app/order/`、`api/order/`、`api/bff/v1/order.proto` 中的 `todo` / `Todo` / `app.todo` 替换为 `order` / `Order` / `app.order`；
   - 在 `app/order/configs/config.yaml` 与 `app/order/Dockerfile` 中分配独立端口（例如 gRPC `:9003`、运维 `:9103`）；
   - 按实际业务修改 `api/order/v1/order.proto`、`api/bff/v1/order.proto` 与 `app/order/internal/data/ent/schema/`；
   - 保留 `app/order/internal/data/order.go` 中的 `applyDataScope` 与 `biz` 中的 `auth.OperatorFromContext(ctx)`，自动享用通用数据权限隔离（`ALL` / `CUSTOM` / `SELF`）。
3. **接入 `app/bff` 统一网关（完全照抄 `todo` 的 4 处改动）**：
   - `app/bff/internal/conf/conf.proto` & `configs/config.yaml`：在 `Clients` 下追加 `order`；
   - `app/bff/internal/data/data.go`：复制 `NewTodoClient` → `NewOrderClient` 并加入 `ProviderSet`；
   - `app/bff/internal/service/`：复制 `todo.go` → `order.go`，并在 `service.go` 的 `ProviderSet` 加入 `NewOrderService`；
   - `app/bff/internal/server/http.go`：注入 `orderSvc` 并调用 `bffv1.RegisterOrderServiceHTTPServer(srv, orderSvc)`。
4. **同步根目录 `Makefile` 并一键代码生成与验证**：
   - 在根目录 `Makefile` 的 `config` / `ent` / `wire` / `build` / `docker-*` 中追加 `order`；
   - 执行：
   ```bash
   make api && make config && make ent && make wire && make vet && make test
   ```
5. **落库建表与动态赋权**：
   - 参考 `deploy/sql/003_todo_schema.sql` 编写 `deploy/sql/004_order_schema.sql`（建业务表 + `INSERT IGNORE` 注册新接口的 Kratos Operation 到 `apis` 表），或直接在管理台网页端「菜单管理 / API 资源管理」手工录入；
   - 在前端「角色管理 → 配置权限」勾选菜单与后端 API 权限即可实时生效。

---

### 6.2 方式二（对照参考）：如果用 `kratos new app/<name> --nomod` 从零初始化

如果你希望了解从官方脚手架改造为本 Monorepo 标准的完整差异，请严格按下方清单处理：

| 分类 | 处理动作 | 具体说明 |
| :--- | :--- | :--- |
| **保留** | `internal/conf/conf.proto`、`internal/biz`、`internal/data`、`internal/service`、`internal/server/grpc.go`、`cmd/<name>/wire.go` | 沿用 Kratos 标准整洁分层与 Wire 编译期装配 |
| **删除** | 服务内 `api/` 目录、根 `buf.yaml`、`third_party/`、`internal/server/http.go`（纯内部服务不需要 HTTP）、演示 `greeter` 代码、原 `Dockerfile` | Monorepo 的 Proto 统一收口在根目录 `api/`，防止多模块 `conf.proto` 冲突；HTTP 统一由 `app/bff` 收口暴露 |
| **新增/替换为 `pkg/` 公共组件** | 1. 日志替换 `pkg/logx.New(...)`<br>2. 可观测替换 `pkg/otelx.Init(...)` + `ServerMetricsMiddleware`<br>3. 注册中心接入 `pkg/registry.NewNacosRegistrar`<br>4. gRPC 中间件挂 `recovery` / `tracing.Server()` / `ratelimit.Server()` / `mdmw.Server()` / `pkgmw.AccessLogMiddleware`<br>5. 独立运维端口暴露 `/metrics` + `/healthz` + `/readyz`（不注册进 Nacos）<br>6. 业务层通过 `auth.OperatorFromContext(ctx)` 读取操作员与 `DataScope`/`ScopeIDs`<br>7. 配置 `buf.gen.config.yaml` 与多阶段非 root `Dockerfile` | 可直接对照 `app/todo/` 逐文件核对，确保全仓日志、链路、指标、鉴权与部署标准 100% 统一 |

---

### 6.3 场景 B：新增一个前端业务页面与按钮权限（3 步零改路由）

1. 在 `view/src/views/biz/order/index.vue` 编写业务页面（复用 `kami-page` / `kami-panel` 样式规范，组件名 `defineOptions({ name: 'BizOrder' })` 与菜单 `name` 保持一致以启用 `KeepAlive`），并在操作按钮上声明 `v-permission="'biz:order:create'"`；
2. 在管理台「系统管理 → 菜单管理」中新增目录（如 `业务管理`）与页面节点，将 `Component` 填为 `views/biz/order/index.vue`，在其下新增按钮权限节点 `biz:order:create`；
3. 在「角色管理 → 配置权限」勾选新菜单与对应后端 API，刷新页面即可看到侧边栏动态出现新菜单——**全程无需修改 `view/src/router/` 任何一行代码**！

### 6.4 场景 C：运行期动态给新接口加限流或排障
无需改代码、无需重启 BFF，直接编辑 Nacos `bff-dynamic.yaml` 并发布：
- 给新下单接口加上按用户限流（走 Redis 集群模式）：
  ```yaml
  - operation: "/api.bff.v1.OrderService/CreateOrder"
    scope: "user"
    mode: "redis"
    qps: 10
    burst: 20
  ```
- 线上排查慢请求或异常：临时把 `log_level` 改为 `"debug"`，排查完毕改回 `"info"`。

---

## 7. 常用研发命令与进阶文档

### Makefile 速查
```bash
make help        # 查看全部命令
make api         # 编译 api/**/*.proto 并生成 openapi.yaml
make config      # 编译全部服务的 internal/conf/conf.proto
make ent         # 重新生成 IAM Ent ORM 代码
make wire        # 重新生成全部服务的 wire_gen.go
make vet         # Go 静态检查
make test        # 运行全仓后端单元测试
make build       # 全栈编译（bin/iam + bin/bff + view/dist）
```

### 进阶文档索引
- **后端架构原理、缓存淘汰策略与源码逐文件导读**：[`docs/IAM_PRODUCTION_GUIDE.md`](./docs/IAM_PRODUCTION_GUIDE.md)
- **前端工程结构与扩展维护说明**：[`view/README.md`](./view/README.md)
- **OpenAPI 3.0 完整 REST 契约**：[`openapi.yaml`](./openapi.yaml)
- **Nacos 动态配置模板**：[`deploy/nacos/bff-dynamic.yaml`](./deploy/nacos/bff-dynamic.yaml)
