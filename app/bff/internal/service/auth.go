package service

import (
	"context"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
)

type AuthService struct {
	// bffv1.UnimplementedAuthServiceServer
	iam iamv1.IamServiceClient
}

func NewAuthService(iam iamv1.IamServiceClient) *AuthService {
	return &AuthService{iam: iam}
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

func (s *AuthService) Logout(ctx context.Context, req *bffv1.LogoutRequest) (*iamv1.LogoutReply, error) {
	op, ok := auth.OperatorFromContext(ctx)
	if !ok {
		return nil, kerrors.Unauthorized("UNAUTHORIZED", "未登录")
	}
	return s.iam.Logout(ctx, &iamv1.LogoutRequest{UserId: op.UserID})
}

func (s *AuthService) GetMe(ctx context.Context, req *bffv1.GetMeRequest) (*iamv1.GetUserReply, error) {
	op, ok := auth.OperatorFromContext(ctx)
	if !ok {
		return nil, kerrors.Unauthorized("UNAUTHORIZED", "未登录")
	}
	return s.iam.GetUser(ctx, &iamv1.GetUserRequest{UserId: op.UserID})
}

func (s *AuthService) CreateRole(ctx context.Context, req *iamv1.CreateRoleRequest) (*iamv1.CreateRoleReply, error) {
	return s.iam.CreateRole(ctx, req)
}

func (s *AuthService) CreatePermission(ctx context.Context, req *iamv1.CreatePermissionRequest) (*iamv1.CreatePermissionReply, error) {
	return s.iam.CreatePermission(ctx, req)
}

func (s *AuthService) AssignRolePermissions(ctx context.Context, req *iamv1.AssignRolePermissionsRequest) (*iamv1.AssignRolePermissionsReply, error) {
	return s.iam.AssignRolePermissions(ctx, req)
}

func (s *AuthService) AssignUserRoles(ctx context.Context, req *iamv1.AssignUserRolesRequest) (*iamv1.AssignUserRolesReply, error) {
	return s.iam.AssignUserRoles(ctx, req)
}
