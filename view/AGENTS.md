# 前端开发规范（`view/` AI Agent 子指南）

本目录为 `kratosv3-monorepo` 的生产级 Vue 3 管理后台工程。
修改本目录代码时，需同时遵循根目录总纲 [`../AGENTS.md`](../AGENTS.md)。

---

## 1. 技术栈与严格类型约束

- **技术栈**：Vue 3.5（`<script setup lang="ts">`）+ TypeScript 6 + Vite 8 + Pinia 4 + Vue Router 5 + **Arco Design Vue 2** + Axios。
- **严格模式**：`tsconfig.app.json` 已开启 `noUncheckedIndexedAccess: true`，访问数组下标或可选字段时必须判空兜底（如 `items ?? []`、`item?.path`）。
- **页面组件命名**：每个可路由页面必须通过 `defineOptions({ name: '<RouteName>' })` 声明组件名，并与数据库 `menus.name` 保持一致，确保 `<keep-alive>` 缓存生效。

---

## 2. Kami · 紙 视觉体系不变量（必须严格保持）

全部设计令牌定义在 `src/styles/kami-tokens.css`，Arco 主题覆写位于 `src/styles/arco-kami.css`。新增任何页面都不得破坏以下风格：

- **色彩层级**：温润羊皮纸页面底色 `#f5f4ed`（`--kami-parchment`）、象牙白静谧容器 `#faf9f5`（`--kami-ivory`）、暖灰边框 `#e8e6dc` / `#e5e3d8` 与暖灰文字层级（`#141413` / `#3d3d3a` / `#504e49` / `#6b6a64`）。**严禁**引入冷蓝灰、炫彩渐变或重阴影。
- **唯一品牌强调色**：墨蓝 `#1B365D`（`--kami-brand`），标签使用实色 `#E4ECF5`（`--kami-tag-bg`）与 `#EEF2F7`（`--kami-quiet-fill`），标签背景禁用 `rgba()`。
- **字体与排版**：页面与分区标题使用 `.kami-h1` / `.kami-h2` / `.kami-h3`（中文衬线栈，字重锁定 `500`，禁用 `700` 粗体、斜体及装饰短线/左侧彩条）；数字、ID、时间、耗时统一加 `.kami-num`（`tabular-nums`）；路径、Operation、TraceID、权限码统一使用 `.kami-code`。
- **编辑式表格**：复用全局 `.arco-table` 覆写（仅保留极细水平分隔线，无竖向网格线与重底色表头）。
- **标准页面骨架**：管理类页面统一采用 `.kami-page` → `.kami-page-header`（标题 + `.kami-subtext` + `.kami-page-actions`）→ `.kami-panel`（`.kami-filter-bar` + `<a-table>` + `.pagination-wrap`）。

---

## 3. 对接后端 Kratos v3 契约约定

- **所有请求必须走 `src/utils/request.ts`**：禁止在页面或 Store 中直接 `new axios`。`request.ts` 统一处理 `Bearer` 注入、401 单飞无感 `RefreshToken`（遇到秒踢 `TOKEN_REVOKED` 直接跳登录不重试）以及读取 `X-Trace-Id` 响应头在报错时透出。
- **`protojson` 的 `int64` 与零值处理**：
  - Kratos 会将 `int64` 字段（如 `id`、`parentId`、`total`、`warehouseIds`、`roleIds`、`latencyMs`）序列化为**字符串**，且可能省略零值字段。
  - 统一使用 `src/types/iam.ts` 里的 `EntityID`、`toIdStr()` 与 `toNum()` 进行规范化后再传入 Arco 组件。
- **查询参数与请求体命名**：
  - `GET` 查询参数使用 `snake_case`（如 `page_size`、`trace_id`、`status_code`、`warehouse_id`），与 Kratos form 标签一致；
  - `POST`/`PUT`/`PATCH` JSON 请求体与响应体使用 `camelCase`（如 `roleIds`、`menuIds`、`apiIds`、`warehouseIds`、`defaultRouter`、`permsCode`、`keepAlive`）。

---

## 4. 动态路由与按钮级权限

- **新增业务页面禁止修改静态路由表**：
  - `src/router/dynamic.ts` 通过 `import.meta.glob` 自动扫描 `src/views/**/*.vue` 并按后端 `menus.component`（如 `views/wms/inventory/index.vue`）动态懒加载挂载。
  - **不要**把业务页面写死进 `src/router/index.ts` 的 `staticRoutes`。
- **按钮权限控制**：
  - 所有增删改等操作按钮统一标注 `v-permission="'<模块>:<资源>:<动作>'"`（或数组形式），由 `src/directives/permission.ts` 自动裁剪无权限节点；
  - 表格内联开关等脚本判断统一调用 `userStore.hasPermission('...')`。

---

## 5. 修改完成前的强制验收

只要修改了 `view/` 下任意文件，必须执行以下命令并确保零报错：

```bash
npm run build   # 同时运行 vue-tsc --build（严格类型检查）与 vite build（生产构建）
```
