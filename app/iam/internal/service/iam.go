package service

import (
	"context"

	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/iam/internal/biz"
)

type IamService struct {
	iamv1.UnimplementedIamServiceServer
	uc *biz.IamUseCase
}

func NewIamService(uc *biz.IamUseCase) *IamService {
	return &IamService{uc: uc}
}

func (s *IamService) Register(ctx context.Context, req *iamv1.RegisterRequest) (*iamv1.RegisterReply, error) {
	u, err := s.uc.Register(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &iamv1.RegisterReply{User: toProtoUser(u)}, nil
}

func (s *IamService) Login(ctx context.Context, req *iamv1.LoginRequest) (*iamv1.LoginReply, error) {
	pair, u, err := s.uc.Login(ctx, req.GetUsername(), req.GetPassword())
	if err != nil {
		return nil, err
	}
	return &iamv1.LoginReply{
		Tokens: &iamv1.TokenPair{
			AccessToken:  pair.AccessToken,
			RefreshToken: pair.RefreshToken,
		},
		User: toProtoUser(u),
	}, nil
}

func (s *IamService) RefreshToken(ctx context.Context, req *iamv1.RefreshTokenRequest) (*iamv1.RefreshTokenReply, error) {
	pair, err := s.uc.RefreshToken(ctx, req.GetRefreshToken())
	if err != nil {
		return nil, err
	}
	return &iamv1.RefreshTokenReply{
		Tokens: &iamv1.TokenPair{
			AccessToken:  pair.AccessToken,
			RefreshToken: pair.RefreshToken,
		},
	}, nil
}

func (s *IamService) Logout(ctx context.Context, req *iamv1.LogoutRequest) (*iamv1.LogoutReply, error) {
	if err := s.uc.Logout(ctx, req.GetUserId()); err != nil {
		return nil, err
	}
	return &iamv1.LogoutReply{}, nil
}

func (s *IamService) GetUser(ctx context.Context, req *iamv1.GetUserRequest) (*iamv1.GetUserReply, error) {
	u, perms, err := s.uc.GetUser(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &iamv1.GetUserReply{
		User:        toProtoUser(u),
		Permissions: perms,
	}, nil
}

func (s *IamService) CheckAuth(ctx context.Context, req *iamv1.CheckAuthRequest) (*iamv1.CheckAuthReply, error) {
	res, err := s.uc.CheckAuth(ctx, req.GetUserId(), req.GetTokenVersion(), req.GetOperation())
	if err != nil {
		return nil, err
	}
	return &iamv1.CheckAuthReply{
		Allowed:    res.Allowed,
		DenyReason: res.DenyReason,
		Roles:      res.Roles,
	}, nil
}

func (s *IamService) CreateRole(ctx context.Context, req *iamv1.CreateRoleRequest) (*iamv1.CreateRoleReply, error) {
	r, err := s.uc.CreateRole(ctx, req.GetCode(), req.GetName())
	if err != nil {
		return nil, err
	}
	return &iamv1.CreateRoleReply{Id: r.ID, Code: r.Code, Name: r.Name}, nil
}

func (s *IamService) CreatePermission(ctx context.Context, req *iamv1.CreatePermissionRequest) (*iamv1.CreatePermissionReply, error) {
	p, err := s.uc.CreatePermission(ctx, req.GetCode(), req.GetName(), req.GetOperation())
	if err != nil {
		return nil, err
	}
	return &iamv1.CreatePermissionReply{Id: p.ID, Code: p.Code, Name: p.Name, Operation: p.Operation}, nil
}

func (s *IamService) AssignRolePermissions(ctx context.Context, req *iamv1.AssignRolePermissionsRequest) (*iamv1.AssignRolePermissionsReply, error) {
	if err := s.uc.AssignRolePermissions(ctx, req.GetRoleId(), req.GetPermissionIds()); err != nil {
		return nil, err
	}
	return &iamv1.AssignRolePermissionsReply{}, nil
}

func (s *IamService) AssignUserRoles(ctx context.Context, req *iamv1.AssignUserRolesRequest) (*iamv1.AssignUserRolesReply, error) {
	if err := s.uc.AssignUserRoles(ctx, req.GetUserId(), req.GetRoleIds()); err != nil {
		return nil, err
	}
	return &iamv1.AssignUserRolesReply{}, nil
}

func toProtoUser(u *biz.User) *iamv1.UserInfo {
	return &iamv1.UserInfo{
		Id:       u.ID,
		Username: u.Username,
		Status:   int32(u.Status),
		Roles:    u.Roles,
	}
}
