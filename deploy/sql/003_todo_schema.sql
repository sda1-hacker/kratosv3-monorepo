-- ============================================================================
-- Todo 模板业务微服务建表与 API 权限初始化 SQL（100% 幂等）
-- 说明：后续新增业务模块（如 order / product / inventory）可直接复制本文件按序号递增命名
--
-- 用法：
--   mysql -u root -p123456 kratos_base < deploy/sql/003_todo_schema.sql
-- ============================================================================

SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS `todos` (
    `id`           BIGINT       NOT NULL AUTO_INCREMENT COMMENT '主键 ID',
    `created_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    `updated_at`   DATETIME(3)  NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    `title`        VARCHAR(128) NOT NULL COMMENT '待办标题',
    `description`  VARCHAR(512) NOT NULL DEFAULT '' COMMENT '详细说明',
    `done`         TINYINT(1)   NOT NULL DEFAULT 0 COMMENT '是否已完成',
    `scope_id`     BIGINT       NOT NULL DEFAULT 0 COMMENT '所属数据范围 ID（CUSTOM 数据权限隔离字段，如部门/租户/门店/仓库）',
    `created_by`   BIGINT       NOT NULL DEFAULT 0 COMMENT '创建人 user_id（SELF 数据权限隔离字段）',
    `deleted_at`   DATETIME(3)  NULL DEFAULT NULL COMMENT '软删除时间',
    PRIMARY KEY (`id`),
    KEY `todo_updated_at` (`updated_at`),
    KEY `todo_scope_id` (`scope_id`),
    KEY `todo_created_by` (`created_by`),
    KEY `todo_deleted_at` (`deleted_at`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='Todo 模板示例表';

-- 将 Todo 模板接口注册进 IAM apis 表（可在前端「角色管理 -> 配置权限 -> 后端 API 权限」直接勾选授权）
INSERT IGNORE INTO `apis` (`id`, `group`, `operation`, `method`, `path`, `description`)
VALUES
    (101, 'Todo模板', '/api.bff.v1.TodoService/ListTodos',  'GET',    '/v1/todos',      '分页查询待办列表（自动按数据权限范围过滤）'),
    (102, 'Todo模板', '/api.bff.v1.TodoService/GetTodo',    'GET',    '/v1/todos/{id}', '查询单条待办详情'),
    (103, 'Todo模板', '/api.bff.v1.TodoService/CreateTodo', 'POST',   '/v1/todos',      '新增待办'),
    (104, 'Todo模板', '/api.bff.v1.TodoService/UpdateTodo', 'PUT',    '/v1/todos/{id}', '编辑待办'),
    (105, 'Todo模板', '/api.bff.v1.TodoService/DeleteTodo', 'DELETE', '/v1/todos/{id}', '软删除待办');

-- 默认同步绑定给超级管理员角色（role_id = 1）
INSERT IGNORE INTO `role_apis` (`role_id`, `api_id`)
SELECT 1, `id` FROM `apis` WHERE `id` BETWEEN 101 AND 105;
