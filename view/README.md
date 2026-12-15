# WMS 权限与管理中枢前端 (`view/`)

基于 **Vue 3.5 + TypeScript + Pinia + Vue Router + Arco Design Vue** 构建的生产级管理后台基座，架构对标 **gin-vue-admin**，视觉体系采用 **Kami · 紙** 温润羊皮纸（`#f5f4ed`）+ 象牙白（`#faf9f5`）+ 墨蓝主色（`#1B365D`）设计语言。

---

## 目录结构

```text
src/
├── api/
│   ├── auth.ts                 # 认证与个人中心（登录/注册/刷新/登出/改密/切换角色/我的菜单）
│   └── system.ts               # 用户/角色/菜单/API/审计日志全量 24 个管理接口
├── directives/
│   └── permission.ts           # v-permission 按钮级权限指令
├── layout/
│   ├── MainLayout.vue          # 主框架（递归侧边栏 + 顶部导航 + 多标签页 TagsView + KeepAlive）
│   └── SidebarMenu.vue         # 递归动态菜单组件
├── router/
│   ├── dynamic.ts              # Vite glob 动态路由挂载器（按后端 menus.component 映射）
│   └── index.ts                # 静态路由 + 路由守卫（自动拉取 Profile 与菜单树）
├── stores/
│   ├── app.ts                  # 侧边栏折叠、多标签页与 KeepAlive 缓存状态
│   └── user.ts                 # 登录态、用户信息、动态菜单树与按钮权限校验
├── styles/
│   ├── kami-tokens.css         # Kami 色彩、字体、间距与通用排版原子类
│   └── arco-kami.css           # Arco Design Vue 墨蓝与暖灰纸面深度主题覆盖
├── types/
│   └── iam.ts                  # 对齐 api/iam/v1/iam.proto 的 TypeScript 契约与 int64 规范化工具
├── utils/
│   ├── icon.ts                 # 后端菜单 icon 名称到 Arco 图标组件映射
│   ├── request.ts              # Axios 封装（单飞无感 RefreshToken + X-Trace-Id 错误透出）
│   └── token.ts                # AccessToken / RefreshToken 本地存取
└── views/
    ├── login/index.vue         # Kami 分栏式登录 / 注册页
    ├── dashboard/index.vue     # 工作台（实时指标 + 近期审计日志 + 快捷入口）
    ├── profile/index.vue       # 个人中心（档案、角色切换、权限码预览、改密）
    ├── error/                  # 403 / 404 页面
    └── system/
        ├── user/index.vue      # 用户管理（新增/编辑/启停秒踢/分配角色/重置密码/软删除）
        ├── role/index.vue      # 角色树 + WMS 数据权限 + 菜单/API 双标签授权抽屉
        ├── menu/index.vue      # 动态目录/菜单/按钮三合一树形管理
        ├── api/index.vue       # 后端 API 资源管理（Operation 鉴权键）
        └── log/index.vue       # 操作审计日志（TraceID 复制 + 一键跳转 Jaeger）
```

---

## 本地启动与构建

```bash
cd view
npm install

# 本地开发（默认 http://localhost:5173，/api 自动代理到 http://127.0.0.1:8000）
npm run dev

# 类型检查 + 生产构建
npm run build
```

> 代理地址与 Jaeger 链接可在 `.env.development` / `.env.production` 中按环境配置。

---

## 后续扩展 WMS 业务页面规范（3 步零侵入接入）

未来新增业务页面（例如入库管理 `views/wms/inbound/index.vue`）：
1. 在 `src/views/wms/inbound/index.vue` 新建页面，使用 `defineOptions({ name: 'WmsInbound' })`（与菜单 `name` 一致以支持 `KeepAlive`），并在操作按钮上标注 `v-permission="'wms:inbound:create'"`；
2. 在「系统管理 → 菜单管理」中新增目录/页面节点，将 `Component` 填为 `views/wms/inbound/index.vue`，并在其下挂接按钮权限码；
3. 在「系统管理 → API 管理」录入后端 Operation，并在「角色管理 → 配置权限」中勾选授权即可立即生效，**无需修改任何前端路由配置文件**。
