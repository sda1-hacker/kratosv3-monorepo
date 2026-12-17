# 仓库开发规范（AI Agent 总指南）

本仓库（`kratosv3-monorepo`）是一套**生产级全栈微服务底座**：
- **后端**：Go (`1.27+`) + **Kratos v3** (`v3.0.0`) + **Ent ORM** + **Redis** + **Nacos** + **OpenTelemetry** + **Prometheus**
- **前端**：Vue 3 + TypeScript + Pinia + Vue Router + Arco Design Vue + **Kami · 紙** 视觉体系（位于 `view/`；修改前端代码时请同时遵循 [`view/AGENTS.md`](./view/AGENTS.md)）

本文件是面向所有 AI Coding Agent 的**全仓唯一事实来源（Single Source of Truth）**。

---

## 1. 仓库目录拓扑

```text
api/               # 全仓 Protobuf 契约与生成桩代码（唯一契约源）
  bff/v1/          # app/bff 对外暴露的 HTTP REST 路由（google.api.http）
  iam/v1/          # app/iam 内部 gRPC 契约与错误码
  todo/v1/         # app/todo 内部 gRPC 契约（黄金模板）
app/
  bff/             # HTTP 统一 API 网关 / BFF 聚合层（:8000）—— 禁止直连 MySQL
  iam/             # 身份认证 + 部门组织 + 动态 RBAC/菜单/API/审计 gRPC 服务（:9000，运维端口 :9100）
  todo/            # ★ 黄金模板业务微服务（:9002，运维端口 :9102）—— 新增微服务直接复制它
pkg/               # Monorepo 共享底座（auth / configx / logx / middleware / otelx / registry）
view/              # Vue 3 + TypeScript + Arco Design Vue 前端工程（详见 view/AGENTS.md）
deploy/
  sql/             # 版本化、100% 幂等的静态建表与种子 SQL（001..003）
  nacos/           # 新环境 Nacos 动态配置完整模板（bff-dynamic.yaml）
  docker-compose.yaml / prometheus.yml
```

---

## 2. 不可触碰的工程红线

1. **严禁手改代码生成产物**：
   - `api/**/*.pb.go`、`openapi.yaml` → 只改 `.proto` 后执行 `make api`
   - `app/*/internal/conf/conf.pb.go` → 只改 `internal/conf/conf.proto` 后执行 `make config`
   - `app/*/internal/data/ent/*.go`（`generate.go` 与 `schema/*.go` 除外）→ 只改 `schema/*.go` 后执行 `make ent`
   - `app/*/cmd/*/wire_gen.go` → 只改 `wire.go` 或 Provider 后执行 `make wire`
2. **Buf v2 Monorepo 隔离规则**：
   - 根目录 `buf.yaml` **只能**包含 `- path: api`，严禁把 `app/*/internal` 加进根 `buf.yaml`（各子服务均有 `conf/conf.proto`，会导致 Buf v2 模块冲突）。每个子服务使用各自的 `buf.gen.config.yaml`。
3. **禁止服务启动期执行 DDL 或 Auto-Seed**：
   - 微服务必须保持纯无状态启动，以兼容生产最小 DML 权限数据库账号和 K8s 多副本并发扩容。
   - 所有建表与初始化权限/菜单数据统一写入 `deploy/sql/` 下的版本化幂等 SQL（`CREATE TABLE IF NOT EXISTS`、`INSERT IGNORE`）。
4. **零硬编码原则**：
   - 严禁在 Go 业务代码中硬编码服务名、IP、端口、数据库 DSN、Redis 密码、JWT 密钥、OTLP 地址或下游服务名；统一通过 `conf.proto`（含 `app.name` / `app.version`）+ `configs/config.yaml`（`main.go` 同时加载 `env.NewSource()` 与 `env.NewSource("KRATOS")`，支持普通环境变量与 `KRATOS_*` 覆盖）或 Nacos 动态配置注入。
5. **保留官方 Kratos Nacos 插件与服务名约定**：
   - `pkg/registry/nacos.go` 使用 `contrib/registry/nacos/v3`（`nacos-sdk-go/v2 v2.3.5`）；注意该插件注册 gRPC 实例时会自动追加 `.grpc` 后缀，所有 gRPC 发现与 `/readyz` 探活必须统一经 `pkg/registry.DialGRPC` / `pkg/registry.GRPCServiceName`。
   - `pkg/configx/nacos.go` 使用 `contrib/config/nacos/v3`（`nacos-sdk-go v1.1.6`），**不要**改成手写自定义 `config.Source`；同时通过 `configx.NewDefaultSource` 兜底，确保全新空 Nacos 也能正常启动并保持 Watch 热监听。
6. **严守 Kratos v3.0.0 真实 API（禁止混用 v2 旧接口）**：
   - gRPC 客户端使用 `kgrpc.NewClient(ctx, opts...)`（不要使用已废弃的 `DialInsecure`/`Dial`）。
   - `middleware/ratelimit` 与 `middleware/circuitbreaker` 已内置于 `github.com/go-kratos/kratos/v3`（无需引入 `aegis`）。
   - Kratos `config.Value.Scan` 按 `json:"..."` 标签反序列化，动态配置结构体（如 `app/bff/internal/conf/dynamic.go`）必须保留 `json` 标签。
7. **安全与业务护栏红线**：
   - 严禁在日志中打印包含明文密码或 Token 的原始请求体（`pkg/middleware.AccessLogMiddleware` 刻意只记录元数据）。
   - 仅当 `server.http.trust_proxy: true` 时才可信任 `X-Forwarded-For` / `X-Real-IP`。
   - 必须保留 IAM 全部防呆与防提权护栏：禁止自删/自禁/非超管自我改角色、禁止非超管操作超管或授予超权角色（`super_admin` / `ALL` / 跨部门 `CUSTOM`）、禁止删禁/裁剪内置 `super_admin` 角色权限或通过删号/禁用/改角色移除最后一名启用中的超管、角色/菜单/部门树更新防环校验、部门启停完整性校验（存在启用子部门禁止停用、禁止向停用部门挂载子部门或用户）、删除角色/菜单/部门前引用校验、软删除自动归档用户名（`__del_<ts>`）释放唯一索引、登录/注册 4 位图形验证码一次性消费（`GETDEL`）。

---

## 3. 整洁架构分层与 `pkg/` 强制复用规范

所有后端微服务（`app/iam`、`app/todo` 及后续新增的 `app/*`）统一遵循：

```text
DTO (api/*) ──► service ──► DO (biz) ──► Repo 接口 (biz) ◄── data (Ent/Redis PO)
```

- **`service`**：只做 Proto DTO ↔ `biz` DO 转换，严禁引入 `data` 或 `ent`。
- **`biz`**：纯领域实体结构体（字段需附清晰中文注释）、业务用例、带错误码的 `kerrors` 与 `Repo` 接口；仅允许为 `ErrorReason` / `Operation` 常量引入 `api/*`，严禁引入 `data` 或 `ent`。
- **`data`**：实现 `biz.*Repo`，持有 `*ent.Client` / `*redis.Client` / `HealthChecker`，并将底层存储错误映射为 `biz` 错误；严禁引入 `service`。
- **`server`**：装配 gRPC/HTTP 服务、中间件链与 Nacos 注册器，不写业务逻辑。
- **`cmd/<service>`**：串联 `pkg/logx`、`pkg/otelx`、独立运维端口（`/metrics` + `/healthz` + `/readyz`，**严禁**注册到 Nacos，进程退出时优雅关闭）与 `wireApp`。

### 必须复用的公共底座组件（`pkg/`）
- **日志**：`pkg/logx.New(...)`（自动注入 OTel `trace_id`/`span_id`，支持 `LevelController` 无锁热调级）。
- **可观测**：`pkg/otelx.Init(...)` + `ServerMetricsMiddleware` / `ClientMetricsMiddleware`。
- **服务发现与拨号**：`pkg/registry.NewNacosRegistrar` / `NewNacosDiscovery` / `DialGRPC`（内置 P2C 负载均衡、熔断、链路追踪、指标与 `mdmw.Client()`）。
- **身份与通用数据权限透传**：
  - IAM 支持 5 档数据权限（`ALL` / `DEPT_AND_CHILD` / `DEPT` / `CUSTOM` / `SELF`），在 `CheckAuth` 中基于 Redis 缓存（`iam:user:dept:<uid>`、`iam:dept:all`）自动将启用中的部门权限展开为下游统一的 `ALL` / `CUSTOM(scope_ids)` / `SELF` 协议，同时返回用户主部门 `dept_id`，由 BFF 调用 `pkg/auth.WithOperator(ctx, op)` 经 Kratos Global Metadata（`x-md-global-*`）透传全链路。
  - IAM 自身的用户管理、部门管理与审计日志均强制执行 `DataScope` 隔离；所有下游 gRPC 服务必须挂载 `mdmw.Server()`，通过 `op, ok := auth.OperatorFromContext(ctx)` 按 `ALL` / `CUSTOM`（`ScopeIDIn`）/ `SELF`（`CreatedByEQ`）过滤数据，并在创建记录未显式指定 `scope_id` 时回填 `op.DeptID`（样板见 `app/todo/internal/biz/todo.go` 与 `data/todo.go`），无需耦合 `departments` 表。
- **网关中间件**：`pkg/middleware`（暴露 `X-Trace-Id` 的 `CORSFilter`、`TraceIDHeaderMiddleware`、`AccessLogMiddleware`、支持 `local`/`redis` 双模式热切换的 `RateLimitManager`）。

---

## 4. 新增业务微服务标准流程

**不要用 `kratos new` 从零拼接**，直接复制黄金模板 **`app/todo`** 并按以下 5 步改造：
1. 复制 `app/todo` → `app/<svc>`（重命名 `cmd/todo` → `cmd/<svc>`）、`api/todo` → `api/<svc>`、`api/bff/v1/todo.proto` → `api/bff/v1/<svc>.proto`。
2. 全局替换 `todo` / `Todo` / `app.todo`，在 `configs/config.yaml` 与 `Dockerfile` 分配独立 gRPC/运维端口，编写 Ent Schema 并复用 `applyDataScope` 数据权限过滤。
3. 参照 `todo` 的 4 处改动接入 `app/bff`：
   - `app/bff/internal/conf/conf.proto` & `configs/config.yaml`（`Clients.<svc>`）
   - `app/bff/internal/data/data.go`（`New<Svc>Client`，调用 `pkgreg.DialGRPC`）
   - `app/bff/internal/service/<svc>.go` & `service.go`（加入 `ProviderSet`）
   - `app/bff/internal/server/http.go`（调用 `Register<Svc>ServiceHTTPServer`）
4. 在 `deploy/sql/00N_<svc>_schema.sql` 编写幂等建表 SQL（菜单与 API 资源可按需写入 SQL 或通过后台管理台录入）。
5. 同步更新根目录 `Makefile`（`config` / `ent` / `wire` / `build-*` / `docker-*`）。

---

## 5. 修改完成前的强制验收清单

每次完成改动后，必须按修改范围执行以下命令并确保**零报错、零警告**：

```bash
# 修改 .proto / conf.proto / Ent Schema / wire.go 后按需执行
make api
make config
make ent
make wire

# 只要改了 Go 代码必须执行
go build ./...
make vet
make test

# 只要改了前端 view/ 代码必须执行
make build-view
```
