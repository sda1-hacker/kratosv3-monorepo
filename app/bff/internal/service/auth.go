package service

import (
	"context"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
)

// AuthService 实现 bffv1.AuthServiceHTTPServer 接口（纯 HTTP BFF 聚合网关，无须嵌入 gRPC Unimplemented 结构体）
type AuthService struct {
	iam iamv1.IamServiceClient
}

var _ bffv1.AuthServiceHTTPServer = (*AuthService)(nil)

func NewAuthService(iam iamv1.IamServiceClient) *AuthService {
	return &AuthService{iam: iam}
}

func requireOperator(ctx context.Context) (*auth.Operator, error) {
	op, ok := auth.OperatorFromContext(ctx)
	if !ok {
		return nil, kerrors.Unauthorized("UNAUTHORIZED", "未登录")
	}
	return op, nil
}

// === 1. 认证与个人中心 ===

func (s *AuthService) GetCaptcha(ctx context.Context, _ *bffv1.GetCaptchaRequest) (*iamv1.GetCaptchaReply, error) {
	return s.iam.GetCaptcha(ctx, &iamv1.EmptyRequest{})
}

func (s *AuthService) Register(ctx context.Context, req *iamv1.RegisterRequest) (*iamv1.RegisterReply, error) {
	return s.iam.Register(ctx, req)
}

func (s *AuthService) Login(ctx context.Context, req *iamv1.LoginRequest) (*iamv1.LoginReply, error) {
	return s.iam.Login(ctx, req)
}

func (s *AuthService) RefreshToken(ctx context.Context, req *iamv1.RefreshTokenRequest) (*iamv1.RefreshTokenReply, error) {
	return s.iam.RefreshToken(ctx, req)
}

func (s *AuthService) Logout(ctx context.Context, _ *bffv1.LogoutRequest) (*iamv1.LogoutReply, error) {
	op, err := requireOperator(ctx)
	if err != nil {
		return nil, err
	}
	return s.iam.Logout(ctx, &iamv1.LogoutRequest{UserId: op.UserID})
}

func (s *AuthService) GetMe(ctx context.Context, _ *bffv1.GetMeRequest) (*iamv1.GetProfileReply, error) {
	op, err := requireOperator(ctx)
	if err != nil {
		return nil, err
	}
	return s.iam.GetProfile(ctx, &iamv1.GetProfileRequest{UserId: op.UserID})
}

func (s *AuthService) UpdateMyProfile(ctx context.Context, req *bffv1.UpdateMyProfileRequest) (*iamv1.UserInfo, error) {
	op, err := requireOperator(ctx)
	if err != nil {
		return nil, err
	}
	return s.iam.UpdateProfile(ctx, &iamv1.UpdateProfileRequest{
		UserId:   op.UserID,
		Nickname: req.GetNickname(),
		Avatar:   req.GetAvatar(),
		Phone:    req.GetPhone(),
		Email:    req.GetEmail(),
	})
}

func (s *AuthService) ChangeMyPassword(ctx context.Context, req *bffv1.ChangeMyPasswordRequest) (*iamv1.EmptyReply, error) {
	op, err := requireOperator(ctx)
	if err != nil {
		return nil, err
	}
	return s.iam.ChangePassword(ctx, &iamv1.ChangePasswordRequest{
		UserId:      op.UserID,
		OldPassword: req.GetOldPassword(),
		NewPassword: req.GetNewPassword(),
	})
}

func (s *AuthService) SwitchMyRole(ctx context.Context, req *bffv1.SwitchMyRoleRequest) (*iamv1.UserInfo, error) {
	op, err := requireOperator(ctx)
	if err != nil {
		return nil, err
	}
	return s.iam.SwitchRole(ctx, &iamv1.SwitchRoleRequest{
		UserId: op.UserID,
		RoleId: req.GetRoleId(),
	})
}

func (s *AuthService) GetMyMenus(ctx context.Context, _ *bffv1.GetMyMenusRequest) (*iamv1.UserMenuTreeReply, error) {
	op, err := requireOperator(ctx)
	if err != nil {
		return nil, err
	}
	return s.iam.GetUserMenuTree(ctx, &iamv1.UserIDRequest{UserId: op.UserID})
}

// === 2. 用户管理 ===

func (s *AuthService) ListUsers(ctx context.Context, req *iamv1.ListUsersRequest) (*iamv1.ListUsersReply, error) {
	return s.iam.ListUsers(ctx, req)
}

func (s *AuthService) CreateUser(ctx context.Context, req *iamv1.CreateUserRequest) (*iamv1.UserInfo, error) {
	return s.iam.CreateUser(ctx, req)
}

func (s *AuthService) UpdateUser(ctx context.Context, req *iamv1.UpdateUserRequest) (*iamv1.UserInfo, error) {
	return s.iam.UpdateUser(ctx, req)
}

func (s *AuthService) DeleteUser(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	return s.iam.DeleteUser(ctx, req)
}

func (s *AuthService) SetUserStatus(ctx context.Context, req *iamv1.SetUserStatusRequest) (*iamv1.EmptyReply, error) {
	return s.iam.SetUserStatus(ctx, req)
}

func (s *AuthService) ResetPassword(ctx context.Context, req *iamv1.ResetPasswordRequest) (*iamv1.EmptyReply, error) {
	return s.iam.ResetPassword(ctx, req)
}

func (s *AuthService) AssignUserRoles(ctx context.Context, req *iamv1.AssignUserRolesRequest) (*iamv1.EmptyReply, error) {
	return s.iam.AssignUserRoles(ctx, req)
}

// === 3. 角色管理 ===

func (s *AuthService) ListRoles(ctx context.Context, req *iamv1.ListRolesRequest) (*iamv1.ListRolesReply, error) {
	return s.iam.ListRoles(ctx, req)
}

func (s *AuthService) CreateRole(ctx context.Context, req *iamv1.CreateRoleRequest) (*iamv1.RoleInfo, error) {
	return s.iam.CreateRole(ctx, req)
}

func (s *AuthService) UpdateRole(ctx context.Context, req *iamv1.UpdateRoleRequest) (*iamv1.RoleInfo, error) {
	return s.iam.UpdateRole(ctx, req)
}

func (s *AuthService) DeleteRole(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	return s.iam.DeleteRole(ctx, req)
}

func (s *AuthService) GetRoleMenuIDs(ctx context.Context, req *iamv1.RoleIDRequest) (*iamv1.IDListReply, error) {
	return s.iam.GetRoleMenuIDs(ctx, req)
}

func (s *AuthService) AssignRoleMenus(ctx context.Context, req *iamv1.AssignRoleMenusRequest) (*iamv1.EmptyReply, error) {
	return s.iam.AssignRoleMenus(ctx, req)
}

func (s *AuthService) GetRoleApiIDs(ctx context.Context, req *iamv1.RoleIDRequest) (*iamv1.IDListReply, error) {
	return s.iam.GetRoleApiIDs(ctx, req)
}

func (s *AuthService) AssignRoleApis(ctx context.Context, req *iamv1.AssignRoleApisRequest) (*iamv1.EmptyReply, error) {
	return s.iam.AssignRoleApis(ctx, req)
}

// === 4. 动态菜单管理 ===

func (s *AuthService) GetMenuTree(ctx context.Context, req *iamv1.EmptyRequest) (*iamv1.MenuTreeReply, error) {
	return s.iam.GetMenuTree(ctx, req)
}

func (s *AuthService) CreateMenu(ctx context.Context, req *iamv1.CreateMenuRequest) (*iamv1.MenuInfo, error) {
	return s.iam.CreateMenu(ctx, req)
}

func (s *AuthService) UpdateMenu(ctx context.Context, req *iamv1.UpdateMenuRequest) (*iamv1.MenuInfo, error) {
	return s.iam.UpdateMenu(ctx, req)
}

func (s *AuthService) DeleteMenu(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	return s.iam.DeleteMenu(ctx, req)
}

// === 5. 后端 API 资源管理 ===

func (s *AuthService) ListApis(ctx context.Context, req *iamv1.ListApisRequest) (*iamv1.ListApisReply, error) {
	return s.iam.ListApis(ctx, req)
}

func (s *AuthService) CreateApi(ctx context.Context, req *iamv1.CreateApiRequest) (*iamv1.ApiInfo, error) {
	return s.iam.CreateApi(ctx, req)
}

func (s *AuthService) UpdateApi(ctx context.Context, req *iamv1.UpdateApiRequest) (*iamv1.ApiInfo, error) {
	return s.iam.UpdateApi(ctx, req)
}

func (s *AuthService) DeleteApi(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	return s.iam.DeleteApi(ctx, req)
}

// === 6. 操作审计日志 ===

func (s *AuthService) ListOperationLogs(ctx context.Context, req *iamv1.ListOperationLogsRequest) (*iamv1.ListOperationLogsReply, error) {
	return s.iam.ListOperationLogs(ctx, req)
}

// === 7. 部门管理 ===

func (s *AuthService) ListDepartments(ctx context.Context, req *iamv1.ListDepartmentsRequest) (*iamv1.DepartmentTreeReply, error) {
	return s.iam.ListDepartments(ctx, req)
}

func (s *AuthService) CreateDepartment(ctx context.Context, req *iamv1.CreateDepartmentRequest) (*iamv1.DepartmentInfo, error) {
	return s.iam.CreateDepartment(ctx, req)
}

func (s *AuthService) UpdateDepartment(ctx context.Context, req *iamv1.UpdateDepartmentRequest) (*iamv1.DepartmentInfo, error) {
	return s.iam.UpdateDepartment(ctx, req)
}

func (s *AuthService) DeleteDepartment(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	return s.iam.DeleteDepartment(ctx, req)
}
