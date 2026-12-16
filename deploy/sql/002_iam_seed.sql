-- ============================================================================
-- Kratos Base IAM 基础种子数据初始化脚本（100% 幂等，可安全重复执行）
-- 说明：
--   1. 系统内置基础数据采用固定 ID（1~99），配合 INSERT IGNORE，多次执行绝不产生重复行
--   2. 默认超级管理员账号：admin / 初始密码：Admin@123456（生产环境首次登录后务必立即修改密码！）
--   3. 适用场景：新环境上线前人工导入、CI/CD 发布流水线或 K8s Pre-Install Job 执行
--
-- 用法示例：
--   mysql -u root -p123456 kratos_base < deploy/sql/002_iam_seed.sql
-- ============================================================================

SET NAMES utf8mb4;

-- ============================================================================
-- 0. 初始化基础部门树
-- ============================================================================
INSERT IGNORE INTO `departments` (`id`, `parent_id`, `name`, `code`, `leader`, `phone`, `email`, `sort`, `status`, `remark`)
VALUES
    (1, 0, '总部',     'HQ',  '系统管理员', '', '', 1,  1, '默认顶级组织'),
    (2, 1, '研发中心', 'RD',  '',           '', '', 10, 1, '技术研发与平台建设'),
    (3, 1, '运营中心', 'OPS', '',           '', '', 20, 1, '业务运营与支持');

-- ============================================================================
-- 1. 初始化内置角色
-- ============================================================================
INSERT IGNORE INTO `roles` (`id`, `parent_id`, `code`, `name`, `default_router`, `data_scope`, `scope_ids`, `sort`, `status`, `remark`)
VALUES
    (1, 0, 'super_admin', '超级管理员', '/system/user', 'ALL',            NULL,          1,  1, '系统内置超级管理员，拥有全部菜单与接口权限'),
    (2, 0, 'operator',    '普通操作员', '/dashboard',   'DEPT_AND_CHILD', NULL,          10, 1, '默认业务操作员角色示例，按本部门及以下数据权限隔离');

-- ============================================================================
-- 2. 初始化默认超级管理员账号（admin / Admin@123456，bcrypt cost=10）
-- ============================================================================
INSERT IGNORE INTO `users` (`id`, `username`, `password_hash`, `nickname`, `avatar`, `phone`, `email`, `status`, `token_version`, `default_role_id`, `dept_id`, `remark`)
VALUES
    (1, 'admin', '$2a$10$Wa6WWkUUd9DXeUBK6fhnP.wzVC.BpH2vWqvEVGkJDOpCAJ2Goq9VG', '系统管理员', '', '', '', 1, 1, 1, 1, '系统初始化超级管理员（首次登录后请立即修改密码）');

INSERT IGNORE INTO `user_roles` (`user_id`, `role_id`) VALUES (1, 1);
-- 兼容存量库：若默认管理员尚未分配部门，则自动归属至总部（id = 1）
UPDATE `users` SET `dept_id` = 1 WHERE `id` = 1 AND `dept_id` = 0;

-- ============================================================================
-- 3. 初始化 Vue3 系统管理动态菜单树与按钮权限码（1-目录 2-菜单页面 3-按钮）
-- ============================================================================
INSERT IGNORE INTO `menus` (`id`, `parent_id`, `type`, `name`, `path`, `component`, `redirect`, `title`, `icon`, `perms_code`, `sort`, `hidden`, `keep_alive`, `status`)
VALUES
    -- 顶层菜单与目录
    (1,  0,  2, 'Dashboard',    '/dashboard',            'views/dashboard/index.vue',   '',             '工作台',   'Odometer',   '',                        1,   0, 1, 1),
    (2,  0,  1, 'System',       '/system',               'Layout',                      '/system/user', '系统管理', 'Setting',    '',                        100, 0, 1, 1),

    -- 系统管理二级页面
    (10, 2,  2, 'SystemUser',   '/system/user',          'views/system/user/index.vue', '',             '用户管理', 'User',       '',                        10,  0, 1, 1),
    (20, 2,  2, 'SystemRole',   '/system/role',          'views/system/role/index.vue', '',             '角色管理', 'UserFilled', '',                        20,  0, 1, 1),
    (26, 2,  2, 'SystemDept',   '/system/dept',          'views/system/dept/index.vue', '',             '部门管理', 'Branch',     '',                        25,  0, 1, 1),
    (30, 2,  2, 'SystemMenu',   '/system/menu',          'views/system/menu/index.vue', '',             '菜单管理', 'Menu',       '',                        30,  0, 1, 1),
    (40, 2,  2, 'SystemApi',    '/system/api',           'views/system/api/index.vue',  '',             'API 管理', 'Connection', '',                        40,  0, 1, 1),
    (50, 2,  2, 'OperationLog', '/system/operation-log', 'views/system/log/index.vue',  '',             '操作日志', 'Document',   '',                        50,  0, 0, 1),

    -- 用户管理按钮权限
    (11, 10, 3, '', '', '', '', '新增用户', '', 'iam:user:create',         1, 0, 1, 1),
    (12, 10, 3, '', '', '', '', '编辑用户', '', 'iam:user:update',         2, 0, 1, 1),
    (13, 10, 3, '', '', '', '', '删除用户', '', 'iam:user:delete',         3, 0, 1, 1),
    (14, 10, 3, '', '', '', '', '启停用户', '', 'iam:user:status',         4, 0, 1, 1),
    (15, 10, 3, '', '', '', '', '重置密码', '', 'iam:user:reset-password', 5, 0, 1, 1),
    (16, 10, 3, '', '', '', '', '分配角色', '', 'iam:user:assign-roles',   6, 0, 1, 1),

    -- 角色管理按钮权限
    (21, 20, 3, '', '', '', '', '新增角色',     '', 'iam:role:create',       1, 0, 1, 1),
    (22, 20, 3, '', '', '', '', '编辑角色',     '', 'iam:role:update',       2, 0, 1, 1),
    (23, 20, 3, '', '', '', '', '删除角色',     '', 'iam:role:delete',       3, 0, 1, 1),
    (24, 20, 3, '', '', '', '', '配置菜单权限', '', 'iam:role:assign-menus', 4, 0, 1, 1),
    (25, 20, 3, '', '', '', '', '配置API权限',  '', 'iam:role:assign-apis',  5, 0, 1, 1),

    -- 部门管理按钮权限
    (27, 26, 3, '', '', '', '', '新增部门', '', 'iam:dept:create', 1, 0, 1, 1),
    (28, 26, 3, '', '', '', '', '编辑部门', '', 'iam:dept:update', 2, 0, 1, 1),
    (29, 26, 3, '', '', '', '', '删除部门', '', 'iam:dept:delete', 3, 0, 1, 1),

    -- 菜单管理按钮权限
    (31, 30, 3, '', '', '', '', '新增菜单', '', 'iam:menu:create', 1, 0, 1, 1),
    (32, 30, 3, '', '', '', '', '编辑菜单', '', 'iam:menu:update', 2, 0, 1, 1),
    (33, 30, 3, '', '', '', '', '删除菜单', '', 'iam:menu:delete', 3, 0, 1, 1),

    -- API 管理按钮权限
    (41, 40, 3, '', '', '', '', '新增API', '', 'iam:api:create', 1, 0, 1, 1),
    (42, 40, 3, '', '', '', '', '编辑API', '', 'iam:api:update', 2, 0, 1, 1),
    (43, 40, 3, '', '', '', '', '删除API', '', 'iam:api:delete', 3, 0, 1, 1);

-- 将全部系统菜单与按钮绑定给超级管理员角色（role_id = 1）
INSERT IGNORE INTO `role_menus` (`role_id`, `menu_id`)
SELECT 1, `id` FROM `menus` WHERE `id` IN (1, 2, 10, 11, 12, 13, 14, 15, 16, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 40, 41, 42, 43, 50);

-- ============================================================================
-- 4. 初始化全部 IAM 后端 API 资源（以 Kratos Operation 为唯一鉴权键）
-- ============================================================================
INSERT IGNORE INTO `apis` (`id`, `group`, `operation`, `method`, `path`, `description`)
VALUES
    -- 用户管理
    (1,  '用户管理', '/api.bff.v1.AuthService/ListUsers',         'GET',    '/v1/system/users',                    '分页查询用户列表'),
    (2,  '用户管理', '/api.bff.v1.AuthService/CreateUser',        'POST',   '/v1/system/users',                    '管理员新增用户'),
    (3,  '用户管理', '/api.bff.v1.AuthService/UpdateUser',        'PUT',    '/v1/system/users/{id}',               '编辑用户资料'),
    (4,  '用户管理', '/api.bff.v1.AuthService/DeleteUser',        'DELETE', '/v1/system/users/{id}',               '软删除用户'),
    (5,  '用户管理', '/api.bff.v1.AuthService/SetUserStatus',     'PATCH',  '/v1/system/users/{id}/status',        '启用/禁用用户（禁用秒踢）'),
    (6,  '用户管理', '/api.bff.v1.AuthService/ResetPassword',     'POST',   '/v1/system/users/{id}/reset-password','管理员重置密码'),
    (7,  '用户管理', '/api.bff.v1.AuthService/AssignUserRoles',   'POST',   '/v1/system/users/{user_id}/roles',    '给用户分配角色'),
    -- 角色管理
    (8,  '角色管理', '/api.bff.v1.AuthService/ListRoles',         'GET',    '/v1/system/roles',                    '查询角色树'),
    (9,  '角色管理', '/api.bff.v1.AuthService/CreateRole',        'POST',   '/v1/system/roles',                    '创建角色'),
    (10, '角色管理', '/api.bff.v1.AuthService/UpdateRole',        'PUT',    '/v1/system/roles/{id}',               '更新角色与数据权限'),
    (11, '角色管理', '/api.bff.v1.AuthService/DeleteRole',        'DELETE', '/v1/system/roles/{id}',               '删除角色'),
    (12, '角色管理', '/api.bff.v1.AuthService/GetRoleMenuIDs',    'GET',    '/v1/system/roles/{role_id}/menus',    '查询角色已绑定菜单ID'),
    (13, '角色管理', '/api.bff.v1.AuthService/AssignRoleMenus',   'POST',   '/v1/system/roles/{role_id}/menus',    '给角色分配菜单/按钮权限'),
    (14, '角色管理', '/api.bff.v1.AuthService/GetRoleApiIDs',     'GET',    '/v1/system/roles/{role_id}/apis',     '查询角色已绑定API ID'),
    (15, '角色管理', '/api.bff.v1.AuthService/AssignRoleApis',    'POST',   '/v1/system/roles/{role_id}/apis',     '给角色分配后端API权限'),
    -- 菜单管理
    (16, '菜单管理', '/api.bff.v1.AuthService/GetMenuTree',       'GET',    '/v1/system/menus/tree',               '查询完整菜单树'),
    (17, '菜单管理', '/api.bff.v1.AuthService/CreateMenu',        'POST',   '/v1/system/menus',                    '新增菜单/按钮'),
    (18, '菜单管理', '/api.bff.v1.AuthService/UpdateMenu',        'PUT',    '/v1/system/menus/{id}',               '编辑菜单/按钮'),
    (19, '菜单管理', '/api.bff.v1.AuthService/DeleteMenu',        'DELETE', '/v1/system/menus/{id}',               '删除菜单/按钮'),
    -- API 资源管理
    (20, 'API管理',  '/api.bff.v1.AuthService/ListApis',          'GET',    '/v1/system/apis',                     '分页查询API资源'),
    (21, 'API管理',  '/api.bff.v1.AuthService/CreateApi',         'POST',   '/v1/system/apis',                     '新增API资源'),
    (22, 'API管理',  '/api.bff.v1.AuthService/UpdateApi',         'PUT',    '/v1/system/apis/{id}',                '更新API资源'),
    (23, 'API管理',  '/api.bff.v1.AuthService/DeleteApi',         'DELETE', '/v1/system/apis/{id}',                '删除API资源'),
    -- 操作审计日志
    (24, '审计日志', '/api.bff.v1.AuthService/ListOperationLogs', 'GET',    '/v1/system/operation-logs',           '分页查询操作审计日志'),
    -- 部门管理
    (25, '部门管理', '/api.bff.v1.AuthService/ListDepartments',   'GET',    '/v1/system/depts',                    '查询部门树'),
    (26, '部门管理', '/api.bff.v1.AuthService/CreateDepartment',  'POST',   '/v1/system/depts',                    '新增部门'),
    (27, '部门管理', '/api.bff.v1.AuthService/UpdateDepartment',  'PUT',    '/v1/system/depts/{id}',               '编辑部门'),
    (28, '部门管理', '/api.bff.v1.AuthService/DeleteDepartment',  'DELETE', '/v1/system/depts/{id}',               '删除部门');

-- 将全部 API 绑定给超级管理员角色（role_id = 1）
INSERT IGNORE INTO `role_apis` (`role_id`, `api_id`)
SELECT 1, `id` FROM `apis` WHERE `id` BETWEEN 1 AND 28;
