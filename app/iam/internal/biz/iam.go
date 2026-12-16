package biz

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"time"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"golang.org/x/crypto/bcrypt"
)

const (
	SuperAdminRoleCode = "super_admin"

	MenuTypeDir    int8 = 1 // 目录
	MenuTypePage   int8 = 2 // 菜单页面
	MenuTypeButton int8 = 3 // 按钮权限点

	DataScopeAll          = "ALL"            // 全部数据
	DataScopeDeptAndChild = "DEPT_AND_CHILD" // 本部门及以下部门数据
	DataScopeDept         = "DEPT"           // 仅本部门数据
	DataScopeCustom       = "CUSTOM"         // 指定部门集合
	DataScopeSelf         = "SELF"           // 仅本人数据
)

var (
	ErrUserNotFound      = kerrors.NotFound(iamv1.ErrorReason_USER_NOT_FOUND.String(), "用户不存在")
	ErrUserAlreadyExists = kerrors.Conflict(iamv1.ErrorReason_USER_ALREADY_EXISTS.String(), "用户名已存在")
	ErrInvalidPassword   = kerrors.Unauthorized(iamv1.ErrorReason_INVALID_PASSWORD.String(), "用户名或密码错误")
	ErrUserDisabled      = kerrors.Forbidden(iamv1.ErrorReason_USER_DISABLED.String(), "账号已被禁用")
	ErrInvalidToken      = kerrors.Unauthorized(iamv1.ErrorReason_INVALID_TOKEN.String(), "Token 无效或已失效")
	ErrPermissionDenied  = kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "权限不足")
	ErrRoleNotFound      = kerrors.NotFound(iamv1.ErrorReason_ROLE_NOT_FOUND.String(), "角色不存在")
	ErrRoleAlreadyExists = kerrors.Conflict(iamv1.ErrorReason_ROLE_ALREADY_EXISTS.String(), "角色编码已存在")
	ErrMenuNotFound      = kerrors.NotFound(iamv1.ErrorReason_MENU_NOT_FOUND.String(), "菜单不存在")
	ErrApiNotFound       = kerrors.NotFound(iamv1.ErrorReason_API_NOT_FOUND.String(), "API 资源不存在")
	ErrApiAlreadyExists  = kerrors.Conflict(iamv1.ErrorReason_API_ALREADY_EXISTS.String(), "API Operation 已存在")
	ErrDeptNotFound      = kerrors.NotFound(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "部门不存在")
	ErrInvalidArgument   = kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "参数不合法")
)

// 基础自服务接口：只要登录且 Token 未被吊销，任何角色都能调用自己的个人中心接口
var selfServiceOperations = map[string]struct{}{
	bffv1.OperationAuthServiceGetMe:            {},
	bffv1.OperationAuthServiceUpdateMyProfile:  {},
	bffv1.OperationAuthServiceLogout:           {},
	bffv1.OperationAuthServiceChangeMyPassword: {},
	bffv1.OperationAuthServiceSwitchMyRole:     {},
	bffv1.OperationAuthServiceGetMyMenus:       {},
}

// === 领域模型（与具体 ORM / Proto 解耦，供 biz / data / service 三层协作） ===

// User 用户领域实体（对应数据库 users 表，支持软删除、多角色与 Token 版本秒踢）
type User struct {
	ID            int64     // 主键 ID
	Username      string    // 登录账号（全系统唯一，创建后不可修改）
	PasswordHash  string    // bcrypt 密码哈希（仅内部校验使用，绝不对外序列化）
	Nickname      string    // 昵称 / 真实姓名
	Avatar        string    // 头像图片 URL
	Phone         string    // 联系手机号
	Email         string    // 联系邮箱
	Status        int8      // 账号状态：1-正常启用，0-已禁用（禁用同时递增 TokenVersion 实现秒踢）
	TokenVersion  int64     // Token 版本号（登出/禁用/改密/删号时递增，配合 Redis 使所有旧 JWT 立即失效）
	DefaultRoleID int64     // 当前默认激活的角色 ID（支持多角色用户在前端切换角色视角）
	DeptID        int64     // 所属部门 ID（0 表示未分配部门）
	DeptName      string    // 所属部门名称（查询展示字段）
	Remark        string    // 备注说明
	RoleIDs       []int64   // 关联的角色 ID 集合（来自 user_roles 关联表）
	Roles         []string  // 关联的角色编码集合（如 ["super_admin", "operator"]）
	CreatedAt     time.Time // 创建时间
}

// Department 组织/部门树形实体（对应数据库 departments 表）
type Department struct {
	ID       int64         // 主键 ID
	ParentID int64         // 父部门 ID（0 表示顶级组织）
	Name     string        // 部门名称
	Code     string        // 部门编码（如 HQ / RD / OPS）
	Leader   string        // 部门负责人
	Phone    string        // 联系电话
	Email    string        // 联系邮箱
	Sort     int32         // 同级排序权重（升序）
	Status   int8          // 状态：1-启用，0-禁用
	Remark   string        // 备注说明
	Children []*Department // 子部门节点列表（内存中组装）
}

// Role 角色领域实体（对标 gin-vue-admin SysAuthority，支持父子角色树与通用资源范围数据权限）
type Role struct {
	ID            int64   // 主键 ID
	ParentID      int64   // 父角色 ID（0 表示顶级角色，用于组装树形角色层级）
	Code          string  // 角色唯一编码（如 super_admin / operator，用于代码级超级管理员识别）
	Name          string  // 角色中文名称
	DefaultRouter string  // 登录后前端默认跳转的首页路由（如 /dashboard 或 /system/user）
	DataScope     string  // 数据权限范围：ALL-全部数据 / CUSTOM-指定范围ID集合 / SELF-仅本人数据
	ScopeIDs      []int64 // 当 DataScope == "CUSTOM" 时，该角色被授权访问的数据范围 ID 列表（如部门/租户/门店/仓库 ID）
	Sort          int32   // 同级排序权重（升序排列，值越小越靠前）
	Status        int8    // 角色状态：1-启用，0-禁用（禁用角色不参与鉴权与菜单合并）
	Remark        string  // 角色职责描述
	Children      []*Role // 子角色节点列表（由 BuildRoleTree 在内存中组装，非数据库字段）
}

// Menu 动态菜单与按钮权限领域实体（对标 gin-vue-admin SysBaseMenu + MenuBtn，三合一树形结构）
type Menu struct {
	ID        int64   // 主键 ID
	ParentID  int64   // 父菜单 ID（0 表示顶级目录或顶级页面）
	Type      int8    // 节点类型：1-目录（MenuTypeDir）、2-菜单页面（MenuTypePage）、3-按钮权限点（MenuTypeButton）
	Name      string  // Vue Router 路由唯一名称（用于前端 keep-alive 匹配）
	Path      string  // 前端路由路径（如 /system/user）
	Component string  // 前端 Vue 组件相对路径（目录填 "Layout"，页面填如 "views/system/user/index.vue"）
	Redirect  string  // 目录默认重定向路径（如 /system -> /system/user）
	Title     string  // 侧边栏菜单标题或按钮名称
	Icon      string  // 菜单图标名称（如 Setting / User）
	PermsCode string  // 前端按钮级权限标识（如 "iam:user:create"，供前端 v-permission 指令显隐控制）
	Sort      int32   // 同级排序权重（升序排列）
	Hidden    bool    // 是否在左侧导航栏隐藏（如详情页路由）
	KeepAlive bool    // 前端页面切换时是否启用 keep-alive 缓存
	Status    int8    // 状态：1-启用，0-禁用（禁用节点不会返回给普通用户）
	Children  []*Menu // 子菜单列表（由 BuildMenuTree 在内存中组装，仅含目录与页面，按钮归入 PermsCode）
}

// Api 后端接口权限资源实体（对标 gin-vue-admin SysApi，以 Kratos Operation 作为唯一鉴权键）
type Api struct {
	ID          int64  // 主键 ID
	Group       string // 接口所属业务模块分组（如 "用户管理"、"角色管理"，供管理台分组展示）
	Operation   string // Kratos Operation 全局唯一标识（如 "/api.bff.v1.AuthService/DeleteUser"，鉴权核心键）
	Method      string // HTTP 请求方法（GET/POST/PUT/PATCH/DELETE，仅作管理台展示）
	Path        string // HTTP 路由路径（如 "/v1/system/users/{id}"，仅作管理台展示）
	Description string // 接口中文功能说明
}

// OperationLog 操作审计日志实体（对标 gin-vue-admin SysOperationRecord，用于全链路安全追溯）
type OperationLog struct {
	ID           int64     // 主键 ID
	OperatorID   int64     // 操作员用户 ID（未登录接口如登录失败时为 0）
	Username     string    // 操作员用户名
	Operation    string    // 被调用的 Kratos Operation
	Method       string    // HTTP 方法（仅审计 POST/PUT/PATCH/DELETE 等写操作）
	Path         string    // 实际请求的 HTTP Path
	ClientIP     string    // 客户端真实 IP（优先取 X-Forwarded-For / X-Real-IP）
	StatusCode   int32     // HTTP 响应状态码（如 200 / 403 / 500）
	LatencyMs    int64     // 请求处理耗时（毫秒）
	ErrorMessage string    // 失败时的错误摘要（成功为空字符串）
	TraceID      string    // OpenTelemetry TraceID（可直接粘贴进 Jaeger 查询跨服务完整调用链）
	CreatedAt    time.Time // 操作发生时间
}

// TokenPair JWT 双令牌响应模型
type TokenPair struct {
	AccessToken  string // 短期访问令牌（默认 2h，放在 Authorization: Bearer <token> 请求头中）
	RefreshToken string // 长期刷新令牌（默认 7d，仅用于调用 /v1/auth/refresh 换发新令牌对）
}

// AuthCheckResult 网关鉴权核心返回结果（由 IAM CheckAuth 返回给 BFF）
type AuthCheckResult struct {
	Allowed      bool     // 是否放行请求
	DenyReason   string   // 拒绝原因码："TOKEN_REVOKED"（被踢/改密/禁用，返回 401）或 "PERMISSION_DENIED"（无接口权限，返回 403）
	Roles        []string // 当前用户所有启用中的角色编码
	DataScope  string   // 多角色合并后的通用数据权限范围（ALL > CUSTOM > SELF）
	ScopeIDs   []int64  // 当 DataScope == "CUSTOM" 时合并去重后的授权范围 ID 集合
}

// ListUsersParams 用户分页列表查询参数
type ListUsersParams struct {
	Keyword  string // 模糊搜索关键词（同时匹配用户名、昵称、手机号）
	Status   *int8  // 可选状态过滤：nil 表示不过滤，1-仅启用，0-仅禁用
	DeptID   *int64 // 可选按部门 ID 筛选（包含该部门及其全部子部门）
	Page     int    // 页码（从 1 开始，默认 1）
	PageSize int    // 每页条数（默认 20，最大 200）
}

// ListDepartmentsParams 部门查询参数
type ListDepartmentsParams struct {
	Keyword string // 模糊搜索关键词（匹配部门名称或编码；非空时返回扁平列表）
	Status  *int8  // 可选状态过滤：nil 表示不过滤，1-启用，0-禁用
}

// ListRolesParams 角色列表查询参数
type ListRolesParams struct {
	Keyword string // 模糊搜索关键词（匹配角色编码或名称；非空时返回扁平列表，空时返回树形结构）
	Status  *int8  // 可选状态过滤：nil 表示不过滤，1-启用，0-禁用
}

// ListApisParams API 资源分页查询参数
type ListApisParams struct {
	Group    string // 按接口分组精确筛选（如 "用户管理"）
	Keyword  string // 模糊搜索关键词（匹配 Operation、Path 或中文描述）
	Page     int    // 页码（从 1 开始）
	PageSize int    // 每页条数
}

// ListOperationLogsParams 操作审计日志分页查询参数
type ListOperationLogsParams struct {
	Username   string // 按操作员用户名模糊查询
	Operation  string // 按 Kratos Operation 模糊查询
	TraceID    string // 按 OpenTelemetry TraceID 精确反查
	StatusCode *int32 // 可选按 HTTP 状态码筛选（例如只查 403 / 500 异常记录）
	Page       int    // 页码（从 1 开始）
	PageSize   int    // 每页条数
}

// IamRepo 由 biz 定义接口、data 层基于 Ent + Redis 实现
type IamRepo interface {
	// 用户 CRUD
	CreateUser(ctx context.Context, u *User, roleIDs []int64) (*User, error)
	UpdateUser(ctx context.Context, u *User) (*User, error)
	UpdateUserProfile(ctx context.Context, u *User) (*User, error)
	SoftDeleteUser(ctx context.Context, id int64) error
	UpdateUserStatus(ctx context.Context, id int64, status int8) error
	UpdateUserPassword(ctx context.Context, id int64, passwordHash string) error
	UpdateUserDefaultRole(ctx context.Context, userID, roleID int64) (*User, error)
	FindUserByUsername(ctx context.Context, username string) (*User, error)
	FindUserByID(ctx context.Context, id int64) (*User, error)
	ListUsers(ctx context.Context, params *ListUsersParams) ([]*User, int64, error)

	// Redis 缓存加速：TokenVersion 秒踢 + 用户角色 + 角色 API 权限 + 登录防爆破锁定
	GetTokenVersion(ctx context.Context, userID int64) (int64, error)
	BumpTokenVersion(ctx context.Context, userID int64) error
	GetUserRoles(ctx context.Context, userID int64) ([]*Role, error)
	GetRoleOperations(ctx context.Context, roleID int64) ([]string, error)
	IsLoginLocked(ctx context.Context, username string) (bool, time.Duration, error)
	RecordLoginFailure(ctx context.Context, username string, maxFailures int, lockDuration time.Duration) (bool, error)
	ClearLoginFailures(ctx context.Context, username string) error

	// 角色管理
	FindRoleByID(ctx context.Context, id int64) (*Role, error)
	ListRoles(ctx context.Context, params *ListRolesParams) ([]*Role, error)
	CreateRole(ctx context.Context, r *Role) (*Role, error)
	UpdateRole(ctx context.Context, r *Role) (*Role, error)
	DeleteRole(ctx context.Context, id int64) error
	CountRoleChildren(ctx context.Context, roleID int64) (int, error)
	CountRoleUsers(ctx context.Context, roleID int64) (int, error)
	CountActiveUsersByRoleCode(ctx context.Context, roleCode string) (int, error)
	GetRoleMenuIDs(ctx context.Context, roleID int64) ([]int64, error)
	AssignRoleMenus(ctx context.Context, roleID int64, menuIDs []int64) error
	GetRoleApiIDs(ctx context.Context, roleID int64) ([]int64, error)
	AssignRoleApis(ctx context.Context, roleID int64, apiIDs []int64) error
	AssignUserRoles(ctx context.Context, userID int64, roleIDs []int64) error

	// 菜单管理
	ListAllMenus(ctx context.Context, enabledOnly bool) ([]*Menu, error)
	ListMenusByRoleIDs(ctx context.Context, roleIDs []int64) ([]*Menu, error)
	CountMenuChildren(ctx context.Context, menuID int64) (int, error)
	CreateMenu(ctx context.Context, m *Menu) (*Menu, error)
	UpdateMenu(ctx context.Context, m *Menu) (*Menu, error)
	DeleteMenu(ctx context.Context, id int64) error

	// API 资源管理
	ListApis(ctx context.Context, params *ListApisParams) ([]*Api, int64, error)
	CreateApi(ctx context.Context, a *Api) (*Api, error)
	UpdateApi(ctx context.Context, a *Api) (*Api, error)
	DeleteApi(ctx context.Context, id int64) error

	// 操作审计日志
	CreateOperationLog(ctx context.Context, l *OperationLog) error
	ListOperationLogs(ctx context.Context, params *ListOperationLogsParams) ([]*OperationLog, int64, error)

	// 部门 / 组织管理
	FindDepartmentByID(ctx context.Context, id int64) (*Department, error)
	ListDepartments(ctx context.Context, params *ListDepartmentsParams) ([]*Department, error)
	CreateDepartment(ctx context.Context, d *Department) (*Department, error)
	UpdateDepartment(ctx context.Context, d *Department) (*Department, error)
	DeleteDepartment(ctx context.Context, id int64) error
	CountDepartmentChildren(ctx context.Context, deptID int64) (int, error)
	CountDepartmentUsers(ctx context.Context, deptID int64) (int, error)
}

type IamUseCase struct {
	repo     IamRepo
	authConf *conf.Auth
	log      *slog.Logger
}

func NewIamUseCase(repo IamRepo, authConf *conf.Auth, logger *slog.Logger) *IamUseCase {
	return &IamUseCase{repo: repo, authConf: authConf, log: logger}
}

// === 1. 认证与个人中心 ===

func (uc *IamUseCase) Register(ctx context.Context, username, password, nickname string) (*User, error) {
	username = strings.TrimSpace(username)
	if username == "" || len(password) < 6 {
		return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "用户名不能为空，且密码至少 6 位")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	if nickname == "" {
		nickname = username
	}
	u, err := uc.repo.CreateUser(ctx, &User{
		Username:     username,
		PasswordHash: string(hashed),
		Nickname:     strings.TrimSpace(nickname),
		Status:       1,
	}, nil)
	if err != nil {
		return nil, err
	}
	uc.log.InfoContext(ctx, "iam user registered", slog.Int64("user_id", u.ID), slog.String("username", u.Username))
	return u, nil
}

func (uc *IamUseCase) Login(ctx context.Context, username, password string) (*TokenPair, *User, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, nil, ErrInvalidPassword
	}

	// 1. 账号防分布式爆破保护：检查是否处于临时锁定窗口
	maxFail, lockDur := uc.loginLockPolicy()
	if maxFail > 0 {
		if locked, ttl, err := uc.repo.IsLoginLocked(ctx, username); err == nil && locked {
			mins := int(ttl.Minutes()) + 1
			return nil, nil, kerrors.New(429, "ACCOUNT_LOCKED", fmt.Sprintf("连续登录失败次数过多，账号已临时锁定，请约 %d 分钟后再试", mins))
		}
	}

	u, err := uc.repo.FindUserByUsername(ctx, username)
	if err != nil {
		if stderrors.Is(err, ErrUserNotFound) {
			uc.recordFailureBestEffort(ctx, username, maxFail, lockDur)
			return nil, nil, ErrInvalidPassword
		}
		return nil, nil, err
	}
	if u.Status != 1 {
		return nil, nil, ErrUserDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		if uc.recordFailureBestEffort(ctx, username, maxFail, lockDur) {
			return nil, nil, kerrors.New(429, "ACCOUNT_LOCKED", "连续登录失败次数过多，账号已临时锁定")
		}
		return nil, nil, ErrInvalidPassword
	}

	// 登录成功清除失败计数
	if maxFail > 0 {
		_ = uc.repo.ClearLoginFailures(ctx, username)
	}

	pair, err := uc.issueTokens(u)
	if err != nil {
		return nil, nil, err
	}
	uc.log.InfoContext(ctx, "iam user logged in", slog.Int64("user_id", u.ID), slog.Any("roles", u.Roles))
	return pair, u, nil
}

func (uc *IamUseCase) loginLockPolicy() (int, time.Duration) {
	if uc.authConf == nil {
		return 0, 0
	}
	maxFail := int(uc.authConf.GetLoginMaxFailures())
	if maxFail <= 0 {
		return 0, 0
	}
	dur := uc.authConf.GetLoginLockDuration().AsDuration()
	if dur <= 0 {
		dur = 15 * time.Minute
	}
	return maxFail, dur
}

func (uc *IamUseCase) recordFailureBestEffort(ctx context.Context, username string, maxFail int, lockDur time.Duration) bool {
	if maxFail <= 0 {
		return false
	}
	locked, err := uc.repo.RecordLoginFailure(ctx, username, maxFail, lockDur)
	if err != nil {
		uc.log.WarnContext(ctx, "record login failure failed", slog.String("username", username), slog.Any("err", err))
		return false
	}
	return locked
}

func (uc *IamUseCase) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims, err := auth.ParseToken(uc.authConf.GetJwtSecret(), refreshToken)
	if err != nil || claims.TokenType != auth.TokenTypeRefresh {
		return nil, ErrInvalidToken
	}
	currentVer, err := uc.repo.GetTokenVersion(ctx, claims.UserID)
	if err != nil || currentVer != claims.TokenVersion {
		return nil, ErrInvalidToken
	}
	u, err := uc.repo.FindUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if u.Status != 1 {
		return nil, ErrUserDisabled
	}
	return uc.issueTokens(u)
}

func (uc *IamUseCase) Logout(ctx context.Context, userID int64) error {
	return uc.repo.BumpTokenVersion(ctx, userID)
}

func (uc *IamUseCase) GetProfile(ctx context.Context, userID int64) (*User, []*Menu, []string, []string, string, error) {
	u, err := uc.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, nil, nil, nil, "", err
	}
	menus, permsCodes, err := uc.GetUserMenuTree(ctx, userID)
	if err != nil {
		return nil, nil, nil, nil, "", err
	}
	roles, err := uc.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, nil, nil, nil, "", err
	}
	// 仅统计启用中的角色权限，同时解析默认激活角色的首页路由（default_router）
	activeRoleIDs := make([]int64, 0, len(roles))
	var defaultRouter string
	for _, r := range roles {
		if r.Status != 1 {
			continue
		}
		activeRoleIDs = append(activeRoleIDs, r.ID)
		if r.ID == u.DefaultRoleID && r.DefaultRouter != "" {
			defaultRouter = r.DefaultRouter
		}
	}
	if defaultRouter == "" {
		for _, r := range roles {
			if r.Status == 1 && r.DefaultRouter != "" {
				defaultRouter = r.DefaultRouter
				break
			}
		}
	}
	if defaultRouter == "" {
		defaultRouter = "/dashboard"
	}
	ops, err := uc.collectUserOperations(ctx, activeRoleIDs)
	if err != nil {
		return nil, nil, nil, nil, "", err
	}
	return u, menus, permsCodes, ops, defaultRouter, nil
}

// UpdateProfile 个人自服务资料修改（仅允许修改本人昵称/头像/手机/邮箱，不触碰部门与管理员备注）
func (uc *IamUseCase) UpdateProfile(ctx context.Context, userID int64, nickname, avatar, phone, email string) (*User, error) {
	if userID <= 0 {
		return nil, ErrInvalidArgument
	}
	return uc.repo.UpdateUserProfile(ctx, &User{
		ID:       userID,
		Nickname: strings.TrimSpace(nickname),
		Avatar:   strings.TrimSpace(avatar),
		Phone:    strings.TrimSpace(phone),
		Email:    strings.TrimSpace(email),
	})
}

func (uc *IamUseCase) ChangePassword(ctx context.Context, userID int64, oldPwd, newPwd string) error {
	if len(newPwd) < 6 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "新密码至少 6 位")
	}
	u, err := uc.repo.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(oldPwd)); err != nil {
		return ErrInvalidPassword
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	// 改密后同时递增 token_version，强制旧会话重新登录
	return uc.repo.UpdateUserPassword(ctx, userID, string(hashed))
}

func (uc *IamUseCase) SwitchRole(ctx context.Context, userID, roleID int64) (*User, error) {
	u, err := uc.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(u.RoleIDs, roleID) {
		return nil, kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "您未拥有该角色，无法切换")
	}
	role, err := uc.repo.FindRoleByID(ctx, roleID)
	if err != nil {
		return nil, err
	}
	if role.Status != 1 {
		return nil, kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "该角色已被禁用，无法切换")
	}
	return uc.repo.UpdateUserDefaultRole(ctx, userID, roleID)
}

// === 2. 核心网关鉴权 ===

func (uc *IamUseCase) CheckAuth(ctx context.Context, userID, tokenVersion int64, operation string) (*AuthCheckResult, error) {
	currentVer, err := uc.repo.GetTokenVersion(ctx, userID)
	if err != nil {
		return nil, err
	}
	if currentVer != tokenVersion {
		return &AuthCheckResult{Allowed: false, DenyReason: "TOKEN_REVOKED"}, nil
	}

	roles, err := uc.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	roleCodes := make([]string, 0, len(roles))
	roleIDs := make([]int64, 0, len(roles))
	for _, r := range roles {
		if r.Status != 1 {
			continue
		}
		roleCodes = append(roleCodes, r.Code)
		roleIDs = append(roleIDs, r.ID)
	}
	// 1. 超级管理员直接放行（拥有全部数据权限）
	if slices.Contains(roleCodes, SuperAdminRoleCode) {
		return &AuthCheckResult{Allowed: true, Roles: roleCodes, DataScope: DataScopeAll}, nil
	}

	dataScope, scopeIDs := uc.resolveDataScope(ctx, userID, roles)

	// 2. 个人自服务接口登录即放行
	if _, ok := selfServiceOperations[operation]; ok {
		return &AuthCheckResult{Allowed: true, Roles: roleCodes, DataScope: dataScope, ScopeIDs: scopeIDs}, nil
	}

	// 3. 动态 RBAC：检查角色绑定的 Kratos Operation 列表（Redis 缓存）
	ops, err := uc.collectUserOperations(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	if slices.Contains(ops, operation) {
		return &AuthCheckResult{Allowed: true, Roles: roleCodes, DataScope: dataScope, ScopeIDs: scopeIDs}, nil
	}
	return &AuthCheckResult{Allowed: false, DenyReason: "PERMISSION_DENIED", Roles: roleCodes}, nil
}

// === 3. 用户管理 ===

func (uc *IamUseCase) ListUsers(ctx context.Context, params *ListUsersParams) ([]*User, int64, error) {
	return uc.repo.ListUsers(ctx, params)
}

func (uc *IamUseCase) CreateUser(ctx context.Context, u *User, rawPassword string, roleIDs []int64) (*User, error) {
	u.Username = strings.TrimSpace(u.Username)
	if u.Username == "" || len(rawPassword) < 6 {
		return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "用户名不能为空，且密码至少 6 位")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(rawPassword), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u.PasswordHash = string(hashed)
	if u.Nickname == "" {
		u.Nickname = u.Username
	}
	if u.Status != 0 {
		u.Status = 1
	}
	if u.DeptID > 0 {
		if _, err := uc.repo.FindDepartmentByID(ctx, u.DeptID); err != nil {
			return nil, err
		}
	}
	return uc.repo.CreateUser(ctx, u, roleIDs)
}

func (uc *IamUseCase) UpdateUser(ctx context.Context, u *User) (*User, error) {
	if u.ID <= 0 {
		return nil, ErrInvalidArgument
	}
	if u.DeptID > 0 {
		if _, err := uc.repo.FindDepartmentByID(ctx, u.DeptID); err != nil {
			return nil, err
		}
	}
	return uc.repo.UpdateUser(ctx, u)
}

func (uc *IamUseCase) DeleteUser(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	// 生产护栏 1：禁止管理员误删当前登录的自己
	if op, ok := auth.OperatorFromContext(ctx); ok && op.UserID == id {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "不能删除当前登录的管理员账号")
	}
	// 生产护栏 2：系统至少保留一名启用中的超级管理员，防止系统锁死
	if err := uc.ensureNotLastSuperAdmin(ctx, id); err != nil {
		return err
	}
	return uc.repo.SoftDeleteUser(ctx, id)
}

func (uc *IamUseCase) SetUserStatus(ctx context.Context, id int64, status int8) error {
	if id <= 0 || (status != 0 && status != 1) {
		return ErrInvalidArgument
	}
	if status == 0 {
		if op, ok := auth.OperatorFromContext(ctx); ok && op.UserID == id {
			return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "不能禁用当前登录的管理员账号")
		}
		if err := uc.ensureNotLastSuperAdmin(ctx, id); err != nil {
			return err
		}
	}
	return uc.repo.UpdateUserStatus(ctx, id, status)
}

func (uc *IamUseCase) ensureNotLastSuperAdmin(ctx context.Context, userID int64) error {
	u, err := uc.repo.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if u.Status != 1 || !slices.Contains(u.Roles, SuperAdminRoleCode) {
		return nil
	}
	activeCount, err := uc.repo.CountActiveUsersByRoleCode(ctx, SuperAdminRoleCode)
	if err != nil {
		return err
	}
	if activeCount <= 1 {
		return kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "系统至少需要保留一名启用中的超级管理员，无法执行此操作")
	}
	return nil
}

func (uc *IamUseCase) ResetPassword(ctx context.Context, id int64, newPassword string) error {
	if id <= 0 || len(newPassword) < 6 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "新密码至少 6 位")
	}
	u, err := uc.repo.FindUserByID(ctx, id)
	if err != nil {
		return err
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	if err := uc.repo.UpdateUserPassword(ctx, id, string(hashed)); err != nil {
		return err
	}
	// 管理员重置密码后同时解除该账号的登录锁定状态
	_ = uc.repo.ClearLoginFailures(ctx, u.Username)
	return nil
}

func (uc *IamUseCase) AssignUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	if userID <= 0 {
		return ErrInvalidArgument
	}
	// 生产护栏：禁止从最后一名启用中的超级管理员身上移除 super_admin 角色，防止全系统锁死
	u, err := uc.repo.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if slices.Contains(u.Roles, SuperAdminRoleCode) {
		roles, err := uc.repo.ListRoles(ctx, nil)
		if err != nil {
			return err
		}
		var superAdminRoleID int64
		for _, r := range roles {
			if r.Code == SuperAdminRoleCode {
				superAdminRoleID = r.ID
				break
			}
		}
		if superAdminRoleID > 0 && !slices.Contains(roleIDs, superAdminRoleID) {
			if err := uc.ensureNotLastSuperAdmin(ctx, userID); err != nil {
				return err
			}
		}
	}
	return uc.repo.AssignUserRoles(ctx, userID, roleIDs)
}

// === 4. 角色管理 ===

func (uc *IamUseCase) ListRoles(ctx context.Context, params *ListRolesParams) ([]*Role, error) {
	flat, err := uc.repo.ListRoles(ctx, params)
	if err != nil {
		return nil, err
	}
	if params != nil && (params.Keyword != "" || params.Status != nil) {
		return flat, nil
	}
	return BuildRoleTree(flat), nil
}

func (uc *IamUseCase) CreateRole(ctx context.Context, r *Role) (*Role, error) {
	r.Code, r.Name = strings.TrimSpace(r.Code), strings.TrimSpace(r.Name)
	if r.Code == "" || r.Name == "" {
		return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "角色编码和名称不能为空")
	}
	if r.DefaultRouter == "" {
		r.DefaultRouter = "/dashboard"
	}
	if r.DataScope == "" {
		r.DataScope = DataScopeAll
	}
	r.Status = 1
	return uc.repo.CreateRole(ctx, r)
}

func (uc *IamUseCase) UpdateRole(ctx context.Context, r *Role) (*Role, error) {
	if r.ID <= 0 || strings.TrimSpace(r.Name) == "" {
		return nil, ErrInvalidArgument
	}
	existing, err := uc.repo.FindRoleByID(ctx, r.ID)
	if err != nil {
		return nil, err
	}
	// 生产护栏：内置 super_admin 角色不可禁用，且数据权限锁定为 ALL
	if existing.Code == SuperAdminRoleCode {
		if r.Status == 0 {
			return nil, kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "系统内置超级管理员角色不可禁用")
		}
		r.DataScope = DataScopeAll
		r.ScopeIDs = nil
	}
	// 生产护栏：角色树防环校验（不能挂到自身或自己的子孙角色下）
	if r.ParentID != 0 {
		allRoles, err := uc.repo.ListRoles(ctx, nil)
		if err != nil {
			return nil, err
		}
		parentMap := make(map[int64]int64, len(allRoles))
		for _, item := range allRoles {
			parentMap[item.ID] = item.ParentID
		}
		if wouldCreateCycle(r.ID, r.ParentID, parentMap) {
			return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "父角色不能设置为自身或其下级子角色")
		}
	}
	if r.DataScope == "" {
		r.DataScope = DataScopeAll
	}
	return uc.repo.UpdateRole(ctx, r)
}

func (uc *IamUseCase) DeleteRole(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	existing, err := uc.repo.FindRoleByID(ctx, id)
	if err != nil {
		return err
	}
	if existing.Code == SuperAdminRoleCode {
		return kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "系统内置超级管理员角色不可删除")
	}
	childCount, err := uc.repo.CountRoleChildren(ctx, id)
	if err != nil {
		return err
	}
	if childCount > 0 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "该角色下仍存在子角色，请先删除或迁移子角色")
	}
	userCount, err := uc.repo.CountRoleUsers(ctx, id)
	if err != nil {
		return err
	}
	if userCount > 0 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "该角色仍绑定了有效用户，请先解除用户角色关联")
	}
	return uc.repo.DeleteRole(ctx, id)
}

func (uc *IamUseCase) GetRoleMenuIDs(ctx context.Context, roleID int64) ([]int64, error) {
	return uc.repo.GetRoleMenuIDs(ctx, roleID)
}

func (uc *IamUseCase) AssignRoleMenus(ctx context.Context, roleID int64, menuIDs []int64) error {
	existing, err := uc.repo.FindRoleByID(ctx, roleID)
	if err != nil {
		return err
	}
	if existing.Code == SuperAdminRoleCode {
		return kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "内置超级管理员默认拥有全部权限，无需单独配置")
	}
	return uc.repo.AssignRoleMenus(ctx, roleID, menuIDs)
}

func (uc *IamUseCase) GetRoleApiIDs(ctx context.Context, roleID int64) ([]int64, error) {
	return uc.repo.GetRoleApiIDs(ctx, roleID)
}

func (uc *IamUseCase) AssignRoleApis(ctx context.Context, roleID int64, apiIDs []int64) error {
	existing, err := uc.repo.FindRoleByID(ctx, roleID)
	if err != nil {
		return err
	}
	if existing.Code == SuperAdminRoleCode {
		return kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "内置超级管理员默认拥有全部权限，无需单独配置")
	}
	return uc.repo.AssignRoleApis(ctx, roleID, apiIDs)
}

// === 5. 动态菜单 & 按钮管理 ===

func (uc *IamUseCase) GetMenuTree(ctx context.Context) ([]*Menu, error) {
	all, err := uc.repo.ListAllMenus(ctx, false)
	if err != nil {
		return nil, err
	}
	return BuildMenuTree(all), nil
}

// GetUserMenuTree 返回当前用户可见的前端路由树（仅目录+菜单）和按钮权限码列表
func (uc *IamUseCase) GetUserMenuTree(ctx context.Context, userID int64) ([]*Menu, []string, error) {
	roles, err := uc.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	var (
		isSuperAdmin bool
		roleIDs      []int64
	)
	for _, r := range roles {
		if r.Status != 1 {
			continue
		}
		if r.Code == SuperAdminRoleCode {
			isSuperAdmin = true
		}
		roleIDs = append(roleIDs, r.ID)
	}

	var flat []*Menu
	if isSuperAdmin {
		flat, err = uc.repo.ListAllMenus(ctx, true)
	} else {
		flat, err = uc.repo.ListMenusByRoleIDs(ctx, roleIDs)
	}
	if err != nil {
		return nil, nil, err
	}

	routeNodes := make([]*Menu, 0, len(flat))
	permSet := make(map[string]struct{})
	perms := make([]string, 0)
	for _, m := range flat {
		if m.PermsCode != "" {
			if _, ok := permSet[m.PermsCode]; !ok {
				permSet[m.PermsCode] = struct{}{}
				perms = append(perms, m.PermsCode)
			}
		}
		if m.Type == MenuTypeDir || m.Type == MenuTypePage {
			routeNodes = append(routeNodes, m)
		}
	}
	sort.Strings(perms)
	return BuildMenuTree(routeNodes), perms, nil
}

func (uc *IamUseCase) CreateMenu(ctx context.Context, m *Menu) (*Menu, error) {
	m.Title = strings.TrimSpace(m.Title)
	if m.Title == "" || m.Type < MenuTypeDir || m.Type > MenuTypeButton {
		return nil, ErrInvalidArgument
	}
	if m.Status != 0 {
		m.Status = 1
	}
	return uc.repo.CreateMenu(ctx, m)
}

func (uc *IamUseCase) UpdateMenu(ctx context.Context, m *Menu) (*Menu, error) {
	if m.ID <= 0 || strings.TrimSpace(m.Title) == "" {
		return nil, ErrInvalidArgument
	}
	// 生产护栏：菜单树防环校验（不能挂到自身或其子菜单下）
	if m.ParentID != 0 {
		allMenus, err := uc.repo.ListAllMenus(ctx, false)
		if err != nil {
			return nil, err
		}
		parentMap := make(map[int64]int64, len(allMenus))
		for _, item := range allMenus {
			parentMap[item.ID] = item.ParentID
		}
		if wouldCreateCycle(m.ID, m.ParentID, parentMap) {
			return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "父菜单不能设置为自身或其子菜单")
		}
	}
	return uc.repo.UpdateMenu(ctx, m)
}

func (uc *IamUseCase) DeleteMenu(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	// 生产护栏：存在子菜单或按钮权限点时禁止直接删除，避免产生孤儿路由
	childCount, err := uc.repo.CountMenuChildren(ctx, id)
	if err != nil {
		return err
	}
	if childCount > 0 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "该菜单下仍存在子菜单或按钮权限点，请先删除子节点")
	}
	return uc.repo.DeleteMenu(ctx, id)
}

// === 6. API 资源管理 ===

func (uc *IamUseCase) ListApis(ctx context.Context, params *ListApisParams) ([]*Api, int64, error) {
	return uc.repo.ListApis(ctx, params)
}

func (uc *IamUseCase) CreateApi(ctx context.Context, a *Api) (*Api, error) {
	a.Group = strings.TrimSpace(a.Group)
	a.Operation = strings.TrimSpace(a.Operation)
	if a.Group == "" || a.Operation == "" {
		return nil, ErrInvalidArgument
	}
	return uc.repo.CreateApi(ctx, a)
}

func (uc *IamUseCase) UpdateApi(ctx context.Context, a *Api) (*Api, error) {
	if a.ID <= 0 || strings.TrimSpace(a.Group) == "" {
		return nil, ErrInvalidArgument
	}
	return uc.repo.UpdateApi(ctx, a)
}

func (uc *IamUseCase) DeleteApi(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	return uc.repo.DeleteApi(ctx, id)
}

// === 7. 操作审计日志 ===

func (uc *IamUseCase) CreateOperationLog(ctx context.Context, l *OperationLog) error {
	if l == nil || l.Operation == "" {
		return nil
	}
	return uc.repo.CreateOperationLog(ctx, l)
}

func (uc *IamUseCase) ListOperationLogs(ctx context.Context, params *ListOperationLogsParams) ([]*OperationLog, int64, error) {
	return uc.repo.ListOperationLogs(ctx, params)
}

// === 辅助函数（纯函数，易于单元测试）===

func (uc *IamUseCase) issueTokens(u *User) (*TokenPair, error) {
	accessToken, refreshToken, err := auth.GenerateTokenPair(
		uc.authConf.GetJwtSecret(),
		uc.authConf.GetAccessTtl().AsDuration(),
		uc.authConf.GetRefreshTtl().AsDuration(),
		u.ID,
		u.Username,
		u.Roles,
		u.TokenVersion,
	)
	if err != nil {
		return nil, err
	}
	return &TokenPair{AccessToken: accessToken, RefreshToken: refreshToken}, nil
}

func (uc *IamUseCase) collectUserOperations(ctx context.Context, roleIDs []int64) ([]string, error) {
	seen := make(map[string]struct{})
	var result []string
	for _, rid := range roleIDs {
		ops, err := uc.repo.GetRoleOperations(ctx, rid)
		if err != nil {
			return nil, err
		}
		for _, op := range ops {
			if _, ok := seen[op]; !ok {
				seen[op] = struct{}{}
				result = append(result, op)
			}
		}
	}
	sort.Strings(result)
	return result, nil
}

// BuildMenuTree 将扁平菜单切片组装为有序树形结构（O(n) 时间复杂度）
func BuildMenuTree(flat []*Menu) []*Menu {
	nodeMap := make(map[int64]*Menu, len(flat))
	clones := make([]*Menu, 0, len(flat))
	for _, m := range flat {
		cp := *m
		cp.Children = nil
		nodeMap[cp.ID] = &cp
		clones = append(clones, &cp)
	}
	sort.Slice(clones, func(i, j int) bool {
		if clones[i].Sort != clones[j].Sort {
			return clones[i].Sort < clones[j].Sort
		}
		return clones[i].ID < clones[j].ID
	})

	var roots []*Menu
	for _, node := range clones {
		if parent, ok := nodeMap[node.ParentID]; ok && node.ParentID != 0 && node.ParentID != node.ID {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	return roots
}

// BuildRoleTree 将扁平角色列表组装为父子树形结构
func BuildRoleTree(flat []*Role) []*Role {
	nodeMap := make(map[int64]*Role, len(flat))
	clones := make([]*Role, 0, len(flat))
	for _, r := range flat {
		cp := *r
		cp.Children = nil
		nodeMap[cp.ID] = &cp
		clones = append(clones, &cp)
	}
	sort.Slice(clones, func(i, j int) bool {
		if clones[i].Sort != clones[j].Sort {
			return clones[i].Sort < clones[j].Sort
		}
		return clones[i].ID < clones[j].ID
	})

	var roots []*Role
	for _, node := range clones {
		if parent, ok := nodeMap[node.ParentID]; ok && node.ParentID != 0 && node.ParentID != node.ID {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	return roots
}

// wouldCreateCycle 检查将 targetID 的父节点改为 newParentID 是否会导致树形结构成环
func wouldCreateCycle(targetID, newParentID int64, parentOf map[int64]int64) bool {
	if newParentID == 0 {
		return false
	}
	if targetID == newParentID {
		return true
	}
	visited := make(map[int64]struct{}, 8)
	cur := newParentID
	for cur != 0 {
		if cur == targetID {
			return true
		}
		if _, seen := visited[cur]; seen {
			break
		}
		visited[cur] = struct{}{}
		cur = parentOf[cur]
	}
	return false
}

// === 8. 部门 / 组织管理 ===

func (uc *IamUseCase) ListDepartments(ctx context.Context, params *ListDepartmentsParams) ([]*Department, error) {
	flat, err := uc.repo.ListDepartments(ctx, params)
	if err != nil {
		return nil, err
	}
	if params != nil && (params.Keyword != "" || params.Status != nil) {
		return flat, nil
	}
	return BuildDepartmentTree(flat), nil
}

func (uc *IamUseCase) CreateDepartment(ctx context.Context, d *Department) (*Department, error) {
	d.Name = strings.TrimSpace(d.Name)
	d.Code = strings.TrimSpace(d.Code)
	if d.Name == "" {
		return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "部门名称不能为空")
	}
	if d.ParentID > 0 {
		if _, err := uc.repo.FindDepartmentByID(ctx, d.ParentID); err != nil {
			return nil, err
		}
	}
	if d.Status != 0 {
		d.Status = 1
	}
	return uc.repo.CreateDepartment(ctx, d)
}

func (uc *IamUseCase) UpdateDepartment(ctx context.Context, d *Department) (*Department, error) {
	d.Name = strings.TrimSpace(d.Name)
	d.Code = strings.TrimSpace(d.Code)
	if d.ID <= 0 || d.Name == "" {
		return nil, ErrInvalidArgument
	}
	if _, err := uc.repo.FindDepartmentByID(ctx, d.ID); err != nil {
		return nil, err
	}
	// 生产护栏：部门树防环校验（不能挂到自身或自己的子孙部门下）
	if d.ParentID != 0 {
		allDepts, err := uc.repo.ListDepartments(ctx, nil)
		if err != nil {
			return nil, err
		}
		parentMap := make(map[int64]int64, len(allDepts))
		for _, item := range allDepts {
			parentMap[item.ID] = item.ParentID
		}
		if wouldCreateCycle(d.ID, d.ParentID, parentMap) {
			return nil, kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "上级部门不能设置为自身或其下级子部门")
		}
	}
	return uc.repo.UpdateDepartment(ctx, d)
}

func (uc *IamUseCase) DeleteDepartment(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	if _, err := uc.repo.FindDepartmentByID(ctx, id); err != nil {
		return err
	}
	childCount, err := uc.repo.CountDepartmentChildren(ctx, id)
	if err != nil {
		return err
	}
	if childCount > 0 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "该部门下仍存在子部门，请先删除或迁移子部门")
	}
	userCount, err := uc.repo.CountDepartmentUsers(ctx, id)
	if err != nil {
		return err
	}
	if userCount > 0 {
		return kerrors.BadRequest(iamv1.ErrorReason_INVALID_ARGUMENT.String(), "该部门下仍有关联用户，请先调整用户所属部门")
	}
	return uc.repo.DeleteDepartment(ctx, id)
}

// resolveDataScope 结合用户的部门归属与部门树，将多角色数据权限统一解析为下游微服务可直接消费的
// ALL / CUSTOM(scope_ids) / SELF 协议（使下游业务无需直接耦合 departments 表）。
func (uc *IamUseCase) resolveDataScope(ctx context.Context, userID int64, roles []*Role) (string, []int64) {
	if len(roles) == 0 {
		return DataScopeSelf, nil
	}
	var (
		needDept          bool
		needDeptAndChild  bool
		hasDeptBasedScope bool
		scopeSet          = make(map[int64]struct{})
	)
	for _, r := range roles {
		if r.Status != 1 {
			continue
		}
		if r.Code == SuperAdminRoleCode || r.DataScope == DataScopeAll {
			return DataScopeAll, nil
		}
		switch r.DataScope {
		case DataScopeCustom:
			hasDeptBasedScope = true
			for _, sid := range r.ScopeIDs {
				if sid > 0 {
					scopeSet[sid] = struct{}{}
				}
			}
		case DataScopeDeptAndChild:
			hasDeptBasedScope = true
			needDeptAndChild = true
		case DataScopeDept:
			hasDeptBasedScope = true
			needDept = true
		}
	}

	if !hasDeptBasedScope {
		return DataScopeSelf, nil
	}

	if needDept || needDeptAndChild {
		if u, err := uc.repo.FindUserByID(ctx, userID); err == nil && u != nil && u.DeptID > 0 {
			scopeSet[u.DeptID] = struct{}{}
			if needDeptAndChild {
				if allDepts, derr := uc.repo.ListDepartments(ctx, nil); derr == nil {
					for _, cid := range collectDeptDescendants(u.DeptID, allDepts) {
						scopeSet[cid] = struct{}{}
					}
				}
			}
		}
	}

	if len(scopeSet) == 0 {
		return DataScopeSelf, nil
	}
	ids := make([]int64, 0, len(scopeSet))
	for sid := range scopeSet {
		ids = append(ids, sid)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return DataScopeCustom, ids
}

// BuildDepartmentTree 将扁平部门列表组装为父子树形结构
func BuildDepartmentTree(flat []*Department) []*Department {
	nodeMap := make(map[int64]*Department, len(flat))
	clones := make([]*Department, 0, len(flat))
	for _, d := range flat {
		cp := *d
		cp.Children = nil
		nodeMap[cp.ID] = &cp
		clones = append(clones, &cp)
	}
	sort.Slice(clones, func(i, j int) bool {
		if clones[i].Sort != clones[j].Sort {
			return clones[i].Sort < clones[j].Sort
		}
		return clones[i].ID < clones[j].ID
	})

	var roots []*Department
	for _, node := range clones {
		if parent, ok := nodeMap[node.ParentID]; ok && node.ParentID != 0 && node.ParentID != node.ID {
			parent.Children = append(parent.Children, node)
		} else {
			roots = append(roots, node)
		}
	}
	return roots
}

// collectDeptDescendants 从部门列表中收集 rootDeptID 自身及其全部子孙部门 ID
func collectDeptDescendants(rootDeptID int64, all []*Department) []int64 {
	childrenOf := make(map[int64][]int64, len(all))
	for _, d := range all {
		if d.ParentID > 0 && d.ParentID != d.ID {
			childrenOf[d.ParentID] = append(childrenOf[d.ParentID], d.ID)
		}
	}
	visited := map[int64]struct{}{rootDeptID: {}}
	queue := []int64{rootDeptID}
	res := []int64{rootDeptID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, childID := range childrenOf[cur] {
			if _, ok := visited[childID]; ok {
				continue
			}
			visited[childID] = struct{}{}
			res = append(res, childID)
			queue = append(queue, childID)
		}
	}
	return res
}

// mergeDataScope 合并用户多角色的数据权限（取并集：ALL > CUSTOM > SELF）
func mergeDataScope(roles []*Role) (string, []int64) {
	if len(roles) == 0 {
		return DataScopeSelf, nil
	}
	scopeSet := make(map[int64]struct{})
	hasCustom := false
	for _, r := range roles {
		if r.Status != 1 {
			continue
		}
		if r.Code == SuperAdminRoleCode || r.DataScope == DataScopeAll {
			return DataScopeAll, nil
		}
		if r.DataScope == DataScopeCustom {
			hasCustom = true
			for _, sid := range r.ScopeIDs {
				scopeSet[sid] = struct{}{}
			}
		}
	}
	if hasCustom {
		ids := make([]int64, 0, len(scopeSet))
		for sid := range scopeSet {
			ids = append(ids, sid)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		return DataScopeCustom, ids
	}
	return DataScopeSelf, nil
}
