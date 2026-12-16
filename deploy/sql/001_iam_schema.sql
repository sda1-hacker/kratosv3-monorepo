-- ============================================================================
-- Kratos Base IAM 核心表结构初始化脚本（MySQL 8.0+ / utf8mb4）
-- 说明：
--   1. 与 app/iam/internal/data/ent/schema/*.go 定义 100% 对齐，供生产/测试环境人工或 CI/CD 执行
--   2. 幂等安全（全部使用 CREATE TABLE IF NOT EXISTS），支持重复执行
--   3. 分布式多副本部署时严禁在业务进程内自动执行 DDL，应由 DBA / 发布流水线 / K8s Job 先行执行本脚本
--
-- 用法示例：
--   mysql -u root -p123456 kratos_base < deploy/sql/001_iam_schema.sql
--   mysql -u root -p123456 kratos_base < deploy/sql/002_iam_seed.sql
-- ============================================================================

SET NAMES utf8mb4;
SET FOREIGN_KEY_CHECKS = 0;

-- 1. 用户表（对标 gin-vue-admin SysUser，支持软删除、默认角色、Token 版本号秒踢）
CREATE TABLE IF NOT EXISTS `users` (
    `id`              BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at`      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at`      DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `username`        VARCHAR(64)  NOT NULL COMMENT '登录用户名（软删除时会追加 __del_<ts> 释放原用户名）',
    `password_hash`   VARCHAR(255) NOT NULL COMMENT 'bcrypt 密码哈希',
    `nickname`        VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '昵称/真实姓名',
    `avatar`          VARCHAR(255) NOT NULL DEFAULT '' COMMENT '头像 URL',
    `phone`           VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '手机号',
    `email`           VARCHAR(128) NOT NULL DEFAULT '' COMMENT '邮箱',
    `status`          TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-正常 0-禁用',
    `token_version`   BIGINT       NOT NULL DEFAULT 1 COMMENT 'Token 版本号，递增即秒踢所有旧 JWT',
    `default_role_id` BIGINT       NOT NULL DEFAULT 0 COMMENT '当前默认激活角色 ID（支持多角色切换）',
    `dept_id`         BIGINT       NOT NULL DEFAULT 0 COMMENT '所属部门 ID（0 表示未分配部门）',
    `remark`          VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    `deleted_at`      DATETIME(3)  NULL DEFAULT NULL COMMENT '软删除时间',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_users_username` (`username`),
    KEY `user_updated_at` (`updated_at`),
    KEY `user_deleted_at` (`deleted_at`),
    KEY `user_status` (`status`),
    KEY `user_dept_id` (`dept_id`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IAM 用户表';

-- 兼容存量库幂等补齐 users.dept_id 列与索引（新库建表时已包含该列，自动跳过）
SET @users_dept_col_exists := (
    SELECT COUNT(*)
    FROM INFORMATION_SCHEMA.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'users'
      AND COLUMN_NAME = 'dept_id'
);
SET @sql_add_users_dept_col := IF(
    @users_dept_col_exists = 0,
    'ALTER TABLE `users` ADD COLUMN `dept_id` BIGINT NOT NULL DEFAULT 0 COMMENT ''所属部门 ID（0 表示未分配部门）'' AFTER `default_role_id`, ADD KEY `user_dept_id` (`dept_id`)',
    'SELECT 1'
);
PREPARE stmt_users_dept FROM @sql_add_users_dept_col;
EXECUTE stmt_users_dept;
DEALLOCATE PREPARE stmt_users_dept;

-- 2. 部门/组织树形表（支撑用户归属与 DEPT / DEPT_AND_CHILD / CUSTOM 数据权限）
CREATE TABLE IF NOT EXISTS `departments` (
    `id`         BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at` DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `parent_id`  BIGINT       NOT NULL DEFAULT 0 COMMENT '父部门 ID（0 表示顶级组织）',
    `name`       VARCHAR(64)  NOT NULL COMMENT '部门名称',
    `code`       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '部门编码（如 HQ / RD / OPS）',
    `leader`     VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '部门负责人',
    `phone`      VARCHAR(32)  NOT NULL DEFAULT '' COMMENT '联系电话',
    `email`      VARCHAR(128) NOT NULL DEFAULT '' COMMENT '联系邮箱',
    `sort`       INT          NOT NULL DEFAULT 0 COMMENT '同级排序（升序）',
    `status`     TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-启用 0-禁用',
    `remark`     VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    PRIMARY KEY (`id`),
    KEY `department_updated_at` (`updated_at`),
    KEY `department_parent_id_sort` (`parent_id`, `sort`),
    KEY `department_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IAM 组织部门表';

-- 2. 角色表（对标 gin-vue-admin SysAuthority，支持父子角色树与通用资源范围数据权限）
CREATE TABLE IF NOT EXISTS `roles` (
    `id`             BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at`     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at`     DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `parent_id`      BIGINT       NOT NULL DEFAULT 0 COMMENT '父角色 ID（0 表示顶级角色）',
    `code`           VARCHAR(64)  NOT NULL COMMENT '角色唯一编码（如 super_admin / operator）',
    `name`           VARCHAR(64)  NOT NULL COMMENT '角色名称',
    `default_router` VARCHAR(128) NOT NULL DEFAULT '/dashboard' COMMENT '登录后前端默认首页路由',
    `data_scope`     VARCHAR(32)  NOT NULL DEFAULT 'ALL' COMMENT '数据权限：ALL-全部 / DEPT_AND_CHILD-本部门及以下 / DEPT-本部门 / CUSTOM-自定义部门 / SELF-仅本人',
    `scope_ids`      JSON         NULL COMMENT '当 data_scope=CUSTOM 时授权的部门 ID 数组',
    `sort`           INT          NOT NULL DEFAULT 0 COMMENT '同级排序（升序）',
    `status`         TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-启用 0-禁用',
    `remark`         VARCHAR(255) NOT NULL DEFAULT '' COMMENT '备注',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_roles_code` (`code`),
    KEY `role_updated_at` (`updated_at`),
    KEY `role_parent_id` (`parent_id`),
    KEY `role_status` (`status`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IAM 角色表';

-- 3. 动态菜单与按钮权限表（对标 gin-vue-admin SysBaseMenu + MenuBtn，三合一树形结构）
CREATE TABLE IF NOT EXISTS `menus` (
    `id`         BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at` DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at` DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `parent_id`  BIGINT       NOT NULL DEFAULT 0 COMMENT '父菜单 ID（0 表示顶级目录/页面）',
    `type`       TINYINT      NOT NULL DEFAULT 2 COMMENT '节点类型：1-目录 2-菜单页面 3-按钮权限点',
    `name`       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT 'Vue Router 路由名称',
    `path`       VARCHAR(128) NOT NULL DEFAULT '' COMMENT '前端路由路径',
    `component`  VARCHAR(128) NOT NULL DEFAULT '' COMMENT '前端组件路径（如 views/system/user/index.vue）',
    `redirect`   VARCHAR(128) NOT NULL DEFAULT '' COMMENT '目录重定向路径',
    `title`      VARCHAR(64)  NOT NULL COMMENT '菜单/按钮展示标题',
    `icon`       VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '菜单图标',
    `perms_code` VARCHAR(128) NOT NULL DEFAULT '' COMMENT '按钮权限标识（如 iam:user:create）',
    `sort`       INT          NOT NULL DEFAULT 0 COMMENT '同级排序（升序）',
    `hidden`     TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否在侧边栏隐藏',
    `keep_alive` TINYINT(1)   NOT NULL DEFAULT 1 COMMENT '前端页面是否缓存',
    `status`     TINYINT      NOT NULL DEFAULT 1 COMMENT '状态：1-启用 0-禁用',
    PRIMARY KEY (`id`),
    KEY `menu_updated_at` (`updated_at`),
    KEY `menu_parent_id_sort` (`parent_id`, `sort`),
    KEY `menu_type` (`type`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IAM 动态菜单与按钮表';

-- 4. 后端 API 资源权限表（对标 gin-vue-admin SysApi，以 Kratos Operation 为唯一鉴权键）
CREATE TABLE IF NOT EXISTS `apis` (
    `id`          BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at`  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at`  DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `group`       VARCHAR(64)  NOT NULL COMMENT '接口模块分组（如 用户管理 / 角色管理）',
    `operation`   VARCHAR(128) NOT NULL COMMENT 'Kratos Operation 全局唯一鉴权标识',
    `method`      VARCHAR(16)  NOT NULL DEFAULT 'POST' COMMENT 'HTTP 方法（后台展示用）',
    `path`        VARCHAR(128) NOT NULL DEFAULT '' COMMENT 'HTTP 路径（后台展示用）',
    `description` VARCHAR(255) NOT NULL DEFAULT '' COMMENT '接口中文说明',
    PRIMARY KEY (`id`),
    UNIQUE KEY `uk_apis_operation` (`operation`),
    KEY `api_updated_at` (`updated_at`),
    KEY `api_group` (`group`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IAM 后端 API 资源表';

-- 5. 操作审计日志表（对标 gin-vue-admin SysOperationRecord，带 OTel TraceID 直达 Jaeger）
CREATE TABLE IF NOT EXISTS `operation_logs` (
    `id`            BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at`    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at`    DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `operator_id`   BIGINT       NOT NULL DEFAULT 0 COMMENT '操作员 user_id',
    `username`      VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '操作员用户名',
    `operation`     VARCHAR(128) NOT NULL COMMENT 'Kratos Operation',
    `method`        VARCHAR(16)  NOT NULL DEFAULT '' COMMENT 'HTTP 方法',
    `path`          VARCHAR(255) NOT NULL DEFAULT '' COMMENT 'HTTP 请求路径',
    `client_ip`     VARCHAR(64)  NOT NULL DEFAULT '' COMMENT '客户端 IP',
    `status_code`   INT          NOT NULL DEFAULT 200 COMMENT 'HTTP 响应状态码',
    `latency_ms`    BIGINT       NOT NULL DEFAULT 0 COMMENT '耗时（毫秒）',
    `error_message` VARCHAR(512) NOT NULL DEFAULT '' COMMENT '错误摘要',
    `trace_id`      VARCHAR(64)  NOT NULL DEFAULT '' COMMENT 'OpenTelemetry TraceID',
    PRIMARY KEY (`id`),
    KEY `operationlog_updated_at` (`updated_at`),
    KEY `operationlog_operator_id` (`operator_id`),
    KEY `operationlog_operation` (`operation`),
    KEY `operationlog_trace_id` (`trace_id`),
    KEY `operationlog_created_at` (`created_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='IAM 操作审计日志表';

-- 6. 用户-角色多对多关联表（与 Ent edge users.roles 表名/列名完全一致）
CREATE TABLE IF NOT EXISTS `user_roles` (
    `user_id` BIGINT NOT NULL COMMENT '用户 ID',
    `role_id` BIGINT NOT NULL COMMENT '角色 ID',
    PRIMARY KEY (`user_id`, `role_id`),
    CONSTRAINT `user_roles_user_id` FOREIGN KEY (`user_id`) REFERENCES `users` (`id`) ON DELETE CASCADE,
    CONSTRAINT `user_roles_role_id` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='用户与角色关联表';

-- 7. 角色-菜单多对多关联表（与 Ent edge roles.menus 表名/列名完全一致）
CREATE TABLE IF NOT EXISTS `role_menus` (
    `role_id` BIGINT NOT NULL COMMENT '角色 ID',
    `menu_id` BIGINT NOT NULL COMMENT '菜单 ID',
    PRIMARY KEY (`role_id`, `menu_id`),
    CONSTRAINT `role_menus_role_id` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE,
    CONSTRAINT `role_menus_menu_id` FOREIGN KEY (`menu_id`) REFERENCES `menus` (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色与菜单关联表';

-- 8. 角色-API 多对多关联表（与 Ent edge roles.apis 表名/列名完全一致）
CREATE TABLE IF NOT EXISTS `role_apis` (
    `role_id` BIGINT NOT NULL COMMENT '角色 ID',
    `api_id`  BIGINT NOT NULL COMMENT 'API ID',
    PRIMARY KEY (`role_id`, `api_id`),
    CONSTRAINT `role_apis_role_id` FOREIGN KEY (`role_id`) REFERENCES `roles` (`id`) ON DELETE CASCADE,
    CONSTRAINT `role_apis_api_id`  FOREIGN KEY (`api_id`)  REFERENCES `apis`  (`id`) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='角色与 API 权限关联表';

SET FOREIGN_KEY_CHECKS = 1;
