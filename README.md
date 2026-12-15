# kratosv3-monorepo（生产级 Kratos v3 微服务 BFF + IAM 底座）

基于 **Kratos v3 + Ent + Redis + Nacos + OpenTelemetry + Prometheus** 构建的 Monorepo 微服务框架底座，权限与动态菜单模型对标 **gin-vue-admin（GVA）**，面向 WMS 等企业级中后台系统。

> 完整架构全景、配置详解、安全护栏、源码导读与 curl 联调手册请直接阅读：**[docs/IAM_PRODUCTION_GUIDE.md](./docs/IAM_PRODUCTION_GUIDE.md)**

---

## 目录结构

```text
api/                        Protobuf 契约与生成的 HTTP/gRPC 代码（根目录自动输出 openapi.yaml）
app/bff/                    统一 HTTP API 网关 / BFF 聚合层（:8000）
app/iam/                    身份认证与动态 RBAC/菜单/审计权限中心（纯 gRPC :9000，运维端口 :9100）
view/                       Vue 3 + TypeScript + Arco Design Vue + Kami 风格生产前端（:5173）
pkg/                        共享底座（auth / configx / logx / middleware / otelx / registry）
deploy/docker-compose.yaml  一键启动 Nacos / Redis / Jaeger / Prometheus
deploy/nacos/               新环境 Nacos 动态配置模板（bff-dynamic.yaml）
deploy/sql/                 100% 幂等静态建表与初始化数据 SQL（分布式多副本安全）
docs/                       完整架构与源码阅读指南
```

## 快速启动

```bash
# 1. 初始化数据库表结构与默认种子数据（admin / Admin@123456，可安全重复执行）
mysql -u root -p123456 -e "CREATE DATABASE IF NOT EXISTS kratos_wms DEFAULT CHARSET utf8mb4 COLLATE utf8mb4_unicode_ci;"
mysql -u root -p123456 kratos_wms < deploy/sql/001_iam_schema.sql
mysql -u root -p123456 kratos_wms < deploy/sql/002_iam_seed.sql

# 2. 启动 Nacos / Redis / Jaeger / Prometheus
docker compose -f deploy/docker-compose.yaml up -d
# （在 http://localhost:8848/nacos 的 kratos 命名空间下导入 deploy/nacos/bff-dynamic.yaml）

# 3. 分别启动 IAM 与 BFF
go run ./app/iam/cmd/iam -conf ./app/iam/configs
go run ./app/bff/cmd/bff -conf ./app/bff/configs

# 4. 启动前端管理台（http://localhost:5173，默认账号 admin / Admin@123456）
cd view && npm install && npm run dev

# 5. 运行后端全仓单元测试 & 前端类型检查构建
go test -v ./...
cd view && npm run build
```
