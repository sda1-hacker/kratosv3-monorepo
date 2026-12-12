package biz

import (
	"context"
	stderrors "errors"
	"log/slog"
	"slices"
	"strings"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"golang.org/x/crypto/bcrypt"
)

const SuperAdminRoleCode = "super_admin"

var (
	ErrUserNotFound            = kerrors.NotFound(iamv1.ErrorReason_USER_NOT_FOUND.String(), "用户不存在")
	ErrUserAlreadyExists       = kerrors.Conflict(iamv1.ErrorReason_USER_ALREADY_EXISTS.String(), "用户名已存在")
	ErrInvalidPassword         = kerrors.Unauthorized(iamv1.ErrorReason_INVALID_PASSWORD.String(), "用户名或密码错误")
	ErrUserDisabled            = kerrors.Forbidden(iamv1.ErrorReason_USER_DISABLED.String(), "账号已被禁用")
	ErrInvalidToken            = kerrors.Unauthorized(iamv1.ErrorReason_INVALID_TOKEN.String(), "Token 无效或已失效")
	ErrPermissionDenied        = kerrors.Forbidden(iamv1.ErrorReason_PERMISSION_DENIED.String(), "权限不足")
	ErrRoleNotFound            = kerrors.NotFound(iamv1.ErrorReason_ROLE_NOT_FOUND.String(), "角色不存在")
	ErrRoleAlreadyExists       = kerrors.Conflict(iamv1.ErrorReason_ROLE_ALREADY_EXISTS.String(), "角色编码已存在")
	ErrPermissionAlreadyExists = kerrors.Conflict(iamv1.ErrorReason_PERMISSION_ALREADY_EXISTS.String(), "权限编码或 Operation 已存在")
)

// 基础登录态放行列表：只要登录且 Token 未被吊销，任何角色都能调自己的 GetMe 和 Logout
var selfServiceOperations = map[string]struct{}{
	bffv1.OperationAuthServiceGetMe:  {},
	bffv1.OperationAuthServiceLogout: {},
}

type User struct {
	ID           int64
	Username     string
	PasswordHash string
	Status       int8
	TokenVersion int64
	RoleIDs      []int64
	Roles        []string
}

type Role struct {
	ID   int64
	Code string
	Name string
}

type Permission struct {
	ID        int64
	Code      string
	Name      string
	Operation string
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
}

type AuthCheckResult struct {
	Allowed    bool
	DenyReason string
	Roles      []string
}

// IamRepo 由 biz 定义、data 实现（内部结合 MySQL Ent + Redis Cache-Aside）
type IamRepo interface {
	CreateUser(ctx context.Context, username, passwordHash string) (*User, error)
	FindUserByUsername(ctx context.Context, username string) (*User, error)
	FindUserByID(ctx context.Context, id int64) (*User, error)

	// Token 版本号（Redis 缓存优先，用于秒踢）
	GetTokenVersion(ctx context.Context, userID int64) (int64, error)
	BumpTokenVersion(ctx context.Context, userID int64) error

	// 角色与权限查询（按角色维度做 Redis 缓存）
	GetRoleOperations(ctx context.Context, roleID int64) ([]string, error)
	GetUserRoles(ctx context.Context, userID int64) ([]*Role, error)

	// 动态 RBAC 管理（写库并主动清理 Redis 缓存）
	CreateRole(ctx context.Context, code, name string) (*Role, error)
	CreatePermission(ctx context.Context, code, name, operation string) (*Permission, error)
	AssignRolePermissions(ctx context.Context, roleID int64, permIDs []int64) error
	AssignUserRoles(ctx context.Context, userID int64, roleIDs []int64) error
}

type IamUseCase struct {
	repo     IamRepo
	authConf *conf.Auth
	log      *slog.Logger
}

func NewIamUseCase(repo IamRepo, authConf *conf.Auth, logger *slog.Logger) *IamUseCase {
	return &IamUseCase{repo: repo, authConf: authConf, log: logger}
}

func (uc *IamUseCase) Register(ctx context.Context, username, password string) (*User, error) {
	username = strings.TrimSpace(username)
	if username == "" || len(password) < 6 {
		return nil, kerrors.BadRequest("INVALID_ARGUMENT", "用户名不能为空，且密码至少 6 位")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u, err := uc.repo.CreateUser(ctx, username, string(hashed))
	if err != nil {
		return nil, err
	}
	uc.log.InfoContext(ctx, "iam user registered", slog.Int64("user_id", u.ID), slog.String("username", u.Username))
	return u, nil
}

func (uc *IamUseCase) Login(ctx context.Context, username, password string) (*TokenPair, *User, error) {
	u, err := uc.repo.FindUserByUsername(ctx, strings.TrimSpace(username))
	if err != nil {
		if stderrors.Is(err, ErrUserNotFound) {
			return nil, nil, ErrInvalidPassword
		}
		return nil, nil, err
	}
	if u.Status != 1 {
		return nil, nil, ErrUserDisabled
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, nil, ErrInvalidPassword
	}
	pair, err := uc.issueTokens(u)
	if err != nil {
		return nil, nil, err
	}
	uc.log.InfoContext(ctx, "iam user logged in", slog.Int64("user_id", u.ID), slog.Any("roles", u.Roles))
	return pair, u, nil
}

func (uc *IamUseCase) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	claims, err := auth.ParseToken(uc.authConf.GetJwtSecret(), refreshToken)
	if err != nil || claims.TokenType != auth.TokenTypeRefresh {
		return nil, ErrInvalidToken
	}
	// 校验 Redis token_version，确保已退出/被踢的 RefreshToken 不能再续期！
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

func (uc *IamUseCase) GetUser(ctx context.Context, userID int64) (*User, []string, error) {
	u, err := uc.repo.FindUserByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	ops, err := uc.collectUserOperations(ctx, u.RoleIDs)
	if err != nil {
		return nil, nil, err
	}
	return u, ops, nil
}

// CheckAuth 核心鉴权方法：1) 校验 Redis token_version 秒踢  2) 校验动态 RBAC 权限
func (uc *IamUseCase) CheckAuth(ctx context.Context, userID, tokenVersion int64, operation string) (*AuthCheckResult, error) {
	// 1. 核对 Token 版本号（走 Redis，0.2ms）
	currentVer, err := uc.repo.GetTokenVersion(ctx, userID)
	if err != nil {
		return nil, err
	}
	if currentVer != tokenVersion {
		return &AuthCheckResult{Allowed: false, DenyReason: "TOKEN_REVOKED"}, nil
	}

	// 2. 加载用户当前角色列表
	roles, err := uc.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return nil, err
	}
	roleCodes := make([]string, 0, len(roles))
	roleIDs := make([]int64, 0, len(roles))
	for _, r := range roles {
		roleCodes = append(roleCodes, r.Code)
		roleIDs = append(roleIDs, r.ID)
	}

	// 3. 基础登录态自服务接口（GetMe / Logout）或超级管理员直接放行
	if _, ok := selfServiceOperations[operation]; ok {
		return &AuthCheckResult{Allowed: true, Roles: roleCodes}, nil
	}
	if slices.Contains(roleCodes, SuperAdminRoleCode) {
		return &AuthCheckResult{Allowed: true, Roles: roleCodes}, nil
	}

	// 4. 动态 RBAC 校验：查每个角色在 Redis 缓存里的 Operation 列表
	ops, err := uc.collectUserOperations(ctx, roleIDs)
	if err != nil {
		return nil, err
	}
	if slices.Contains(ops, operation) {
		return &AuthCheckResult{Allowed: true, Roles: roleCodes}, nil
	}
	return &AuthCheckResult{Allowed: false, DenyReason: "PERMISSION_DENIED", Roles: roleCodes}, nil
}

func (uc *IamUseCase) CreateRole(ctx context.Context, code, name string) (*Role, error) {
	code, name = strings.TrimSpace(code), strings.TrimSpace(name)
	if code == "" || name == "" {
		return nil, kerrors.BadRequest("INVALID_ARGUMENT", "角色编码和名称不能为空")
	}
	return uc.repo.CreateRole(ctx, code, name)
}

func (uc *IamUseCase) CreatePermission(ctx context.Context, code, name, operation string) (*Permission, error) {
	code, name, operation = strings.TrimSpace(code), strings.TrimSpace(name), strings.TrimSpace(operation)
	if code == "" || name == "" || operation == "" {
		return nil, kerrors.BadRequest("INVALID_ARGUMENT", "权限编码、名称和 Operation 不能为空")
	}
	return uc.repo.CreatePermission(ctx, code, name, operation)
}

func (uc *IamUseCase) AssignRolePermissions(ctx context.Context, roleID int64, permIDs []int64) error {
	return uc.repo.AssignRolePermissions(ctx, roleID, permIDs)
}

func (uc *IamUseCase) AssignUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	return uc.repo.AssignUserRoles(ctx, userID, roleIDs)
}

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
	return result, nil
}
