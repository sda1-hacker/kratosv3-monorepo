package service

import (
	"context"
	"time"

	iamv1 "kratosv3-monorepo/api/iam/v1"
	"kratosv3-monorepo/app/iam/internal/biz"
)

// IamService 实现 iamv1.IamServiceServer gRPC 接口，负责 Proto 与领域模型转换
type IamService struct {
	iamv1.UnimplementedIamServiceServer
	uc *biz.IamUseCase // IAM 核心业务用例
}

func NewIamService(uc *biz.IamUseCase) *IamService {
	return &IamService{uc: uc}
}

// === 1. 认证与个人中心 ===

func (s *IamService) GetCaptcha(ctx context.Context, _ *iamv1.EmptyRequest) (*iamv1.GetCaptchaReply, error) {
	info, err := s.uc.GetCaptcha(ctx)
	if err != nil {
		return nil, err
	}
	return &iamv1.GetCaptchaReply{
		Enabled:       info.Enabled,
		CaptchaId:     info.CaptchaID,
		PicBase64:     info.PicBase64,
		CaptchaLength: info.CaptchaLength,
	}, nil
}

func (s *IamService) Register(ctx context.Context, req *iamv1.RegisterRequest) (*iamv1.RegisterReply, error) {
	u, err := s.uc.Register(ctx, req.GetUsername(), req.GetPassword(), req.GetNickname(), req.GetCaptchaId(), req.GetCaptchaCode())
	if err != nil {
		return nil, err
	}
	return &iamv1.RegisterReply{User: toProtoUser(u)}, nil
}

func (s *IamService) Login(ctx context.Context, req *iamv1.LoginRequest) (*iamv1.LoginReply, error) {
	pair, u, err := s.uc.Login(ctx, req.GetUsername(), req.GetPassword(), req.GetCaptchaId(), req.GetCaptchaCode())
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

func (s *IamService) GetProfile(ctx context.Context, req *iamv1.GetProfileRequest) (*iamv1.GetProfileReply, error) {
	u, menus, permsCodes, ops, defaultRouter, err := s.uc.GetProfile(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &iamv1.GetProfileReply{
		User:          toProtoUser(u),
		Menus:         toProtoMenus(menus),
		PermsCodes:    permsCodes,
		ApiOperations: ops,
		DefaultRouter: defaultRouter,
	}, nil
}

func (s *IamService) UpdateProfile(ctx context.Context, req *iamv1.UpdateProfileRequest) (*iamv1.UserInfo, error) {
	u, err := s.uc.UpdateProfile(ctx, req.GetUserId(), req.GetNickname(), req.GetAvatar(), req.GetPhone(), req.GetEmail())
	if err != nil {
		return nil, err
	}
	return toProtoUser(u), nil
}

func (s *IamService) ChangePassword(ctx context.Context, req *iamv1.ChangePasswordRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.ChangePassword(ctx, req.GetUserId(), req.GetOldPassword(), req.GetNewPassword()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) SwitchRole(ctx context.Context, req *iamv1.SwitchRoleRequest) (*iamv1.UserInfo, error) {
	u, err := s.uc.SwitchRole(ctx, req.GetUserId(), req.GetRoleId())
	if err != nil {
		return nil, err
	}
	return toProtoUser(u), nil
}

// === 2. 核心网关鉴权 ===

func (s *IamService) CheckAuth(ctx context.Context, req *iamv1.CheckAuthRequest) (*iamv1.CheckAuthReply, error) {
	res, err := s.uc.CheckAuth(ctx, req.GetUserId(), req.GetTokenVersion(), req.GetOperation())
	if err != nil {
		return nil, err
	}
	return &iamv1.CheckAuthReply{
		Allowed:    res.Allowed,
		DenyReason: res.DenyReason,
		Roles:      res.Roles,
		DataScope:  res.DataScope,
		ScopeIds:   res.ScopeIDs,
		DeptId:     res.DeptID,
	}, nil
}

// === 3. 用户管理 ===

func (s *IamService) ListUsers(ctx context.Context, req *iamv1.ListUsersRequest) (*iamv1.ListUsersReply, error) {
	params := &biz.ListUsersParams{
		Keyword:  req.GetKeyword(),
		Page:     int(req.GetPage()),
		PageSize: int(req.GetPageSize()),
	}
	if req.Status != nil {
		st := int8(req.GetStatus())
		params.Status = &st
	}
	if req.DeptId != nil {
		did := req.GetDeptId()
		params.DeptID = &did
	}
	items, total, err := s.uc.ListUsers(ctx, params)
	if err != nil {
		return nil, err
	}
	pbItems := make([]*iamv1.UserInfo, 0, len(items))
	for _, u := range items {
		pbItems = append(pbItems, toProtoUser(u))
	}
	return &iamv1.ListUsersReply{Items: pbItems, Total: total}, nil
}

func (s *IamService) CreateUser(ctx context.Context, req *iamv1.CreateUserRequest) (*iamv1.UserInfo, error) {
	u, err := s.uc.CreateUser(ctx, &biz.User{
		Username: req.GetUsername(),
		Nickname: req.GetNickname(),
		Phone:    req.GetPhone(),
		Email:    req.GetEmail(),
		Status:   int8(req.GetStatus()),
		DeptID:   req.GetDeptId(),
		Remark:   req.GetRemark(),
	}, req.GetPassword(), req.GetRoleIds())
	if err != nil {
		return nil, err
	}
	return toProtoUser(u), nil
}

func (s *IamService) UpdateUser(ctx context.Context, req *iamv1.UpdateUserRequest) (*iamv1.UserInfo, error) {
	u, err := s.uc.UpdateUser(ctx, &biz.User{
		ID:       req.GetId(),
		Nickname: req.GetNickname(),
		Avatar:   req.GetAvatar(),
		Phone:    req.GetPhone(),
		Email:    req.GetEmail(),
		DeptID:   req.GetDeptId(),
		Remark:   req.GetRemark(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoUser(u), nil
}

func (s *IamService) DeleteUser(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.DeleteUser(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) SetUserStatus(ctx context.Context, req *iamv1.SetUserStatusRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.SetUserStatus(ctx, req.GetId(), int8(req.GetStatus())); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) ResetPassword(ctx context.Context, req *iamv1.ResetPasswordRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.ResetPassword(ctx, req.GetId(), req.GetNewPassword()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) AssignUserRoles(ctx context.Context, req *iamv1.AssignUserRolesRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.AssignUserRoles(ctx, req.GetUserId(), req.GetRoleIds()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

// === 4. 角色管理 ===

func (s *IamService) ListRoles(ctx context.Context, req *iamv1.ListRolesRequest) (*iamv1.ListRolesReply, error) {
	params := &biz.ListRolesParams{Keyword: req.GetKeyword()}
	if req.Status != nil {
		st := int8(req.GetStatus())
		params.Status = &st
	}
	items, err := s.uc.ListRoles(ctx, params)
	if err != nil {
		return nil, err
	}
	return &iamv1.ListRolesReply{Items: toProtoRoles(items)}, nil
}

func (s *IamService) CreateRole(ctx context.Context, req *iamv1.CreateRoleRequest) (*iamv1.RoleInfo, error) {
	r, err := s.uc.CreateRole(ctx, &biz.Role{
		ParentID:      req.GetParentId(),
		Code:          req.GetCode(),
		Name:          req.GetName(),
		DefaultRouter: req.GetDefaultRouter(),
		DataScope:     req.GetDataScope(),
		ScopeIDs:      req.GetScopeIds(),
		Sort:          req.GetSort(),
		Remark:        req.GetRemark(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoRole(r), nil
}

func (s *IamService) UpdateRole(ctx context.Context, req *iamv1.UpdateRoleRequest) (*iamv1.RoleInfo, error) {
	r, err := s.uc.UpdateRole(ctx, &biz.Role{
		ID:            req.GetId(),
		ParentID:      req.GetParentId(),
		Name:          req.GetName(),
		DefaultRouter: req.GetDefaultRouter(),
		DataScope:     req.GetDataScope(),
		ScopeIDs:      req.GetScopeIds(),
		Sort:          req.GetSort(),
		Status:        int8(req.GetStatus()),
		Remark:        req.GetRemark(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoRole(r), nil
}

func (s *IamService) DeleteRole(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.DeleteRole(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) GetRoleMenuIDs(ctx context.Context, req *iamv1.RoleIDRequest) (*iamv1.IDListReply, error) {
	ids, err := s.uc.GetRoleMenuIDs(ctx, req.GetRoleId())
	if err != nil {
		return nil, err
	}
	return &iamv1.IDListReply{Ids: ids}, nil
}

func (s *IamService) AssignRoleMenus(ctx context.Context, req *iamv1.AssignRoleMenusRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.AssignRoleMenus(ctx, req.GetRoleId(), req.GetMenuIds()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) GetRoleApiIDs(ctx context.Context, req *iamv1.RoleIDRequest) (*iamv1.IDListReply, error) {
	ids, err := s.uc.GetRoleApiIDs(ctx, req.GetRoleId())
	if err != nil {
		return nil, err
	}
	return &iamv1.IDListReply{Ids: ids}, nil
}

func (s *IamService) AssignRoleApis(ctx context.Context, req *iamv1.AssignRoleApisRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.AssignRoleApis(ctx, req.GetRoleId(), req.GetApiIds()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

// === 5. 菜单管理 ===

func (s *IamService) GetMenuTree(ctx context.Context, _ *iamv1.EmptyRequest) (*iamv1.MenuTreeReply, error) {
	tree, err := s.uc.GetMenuTree(ctx)
	if err != nil {
		return nil, err
	}
	return &iamv1.MenuTreeReply{Items: toProtoMenus(tree)}, nil
}

func (s *IamService) GetUserMenuTree(ctx context.Context, req *iamv1.UserIDRequest) (*iamv1.UserMenuTreeReply, error) {
	tree, perms, err := s.uc.GetUserMenuTree(ctx, req.GetUserId())
	if err != nil {
		return nil, err
	}
	return &iamv1.UserMenuTreeReply{
		Menus:      toProtoMenus(tree),
		PermsCodes: perms,
	}, nil
}

func (s *IamService) CreateMenu(ctx context.Context, req *iamv1.CreateMenuRequest) (*iamv1.MenuInfo, error) {
	m, err := s.uc.CreateMenu(ctx, &biz.Menu{
		ParentID:  req.GetParentId(),
		Type:      int8(req.GetType()),
		Name:      req.GetName(),
		Path:      req.GetPath(),
		Component: req.GetComponent(),
		Redirect:  req.GetRedirect(),
		Title:     req.GetTitle(),
		Icon:      req.GetIcon(),
		PermsCode: req.GetPermsCode(),
		Sort:      req.GetSort(),
		Hidden:    req.GetHidden(),
		KeepAlive: req.GetKeepAlive(),
		Status:    int8(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	return toProtoMenu(m), nil
}

func (s *IamService) UpdateMenu(ctx context.Context, req *iamv1.UpdateMenuRequest) (*iamv1.MenuInfo, error) {
	m, err := s.uc.UpdateMenu(ctx, &biz.Menu{
		ID:        req.GetId(),
		ParentID:  req.GetParentId(),
		Type:      int8(req.GetType()),
		Name:      req.GetName(),
		Path:      req.GetPath(),
		Component: req.GetComponent(),
		Redirect:  req.GetRedirect(),
		Title:     req.GetTitle(),
		Icon:      req.GetIcon(),
		PermsCode: req.GetPermsCode(),
		Sort:      req.GetSort(),
		Hidden:    req.GetHidden(),
		KeepAlive: req.GetKeepAlive(),
		Status:    int8(req.GetStatus()),
	})
	if err != nil {
		return nil, err
	}
	return toProtoMenu(m), nil
}

func (s *IamService) DeleteMenu(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.DeleteMenu(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

// === 6. API 资源管理 ===

func (s *IamService) ListApis(ctx context.Context, req *iamv1.ListApisRequest) (*iamv1.ListApisReply, error) {
	items, total, err := s.uc.ListApis(ctx, &biz.ListApisParams{
		Group:    req.GetGroup(),
		Keyword:  req.GetKeyword(),
		Page:     int(req.GetPage()),
		PageSize: int(req.GetPageSize()),
	})
	if err != nil {
		return nil, err
	}
	pbItems := make([]*iamv1.ApiInfo, 0, len(items))
	for _, a := range items {
		pbItems = append(pbItems, toProtoApi(a))
	}
	return &iamv1.ListApisReply{Items: pbItems, Total: total}, nil
}

func (s *IamService) CreateApi(ctx context.Context, req *iamv1.CreateApiRequest) (*iamv1.ApiInfo, error) {
	a, err := s.uc.CreateApi(ctx, &biz.Api{
		Group:       req.GetGroup(),
		Operation:   req.GetOperation(),
		Method:      req.GetMethod(),
		Path:        req.GetPath(),
		Description: req.GetDescription(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoApi(a), nil
}

func (s *IamService) UpdateApi(ctx context.Context, req *iamv1.UpdateApiRequest) (*iamv1.ApiInfo, error) {
	a, err := s.uc.UpdateApi(ctx, &biz.Api{
		ID:          req.GetId(),
		Group:       req.GetGroup(),
		Method:      req.GetMethod(),
		Path:        req.GetPath(),
		Description: req.GetDescription(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoApi(a), nil
}

func (s *IamService) DeleteApi(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.DeleteApi(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

// === 7. 操作审计日志 ===

func (s *IamService) CreateOperationLog(ctx context.Context, req *iamv1.CreateOperationLogRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.CreateOperationLog(ctx, &biz.OperationLog{
		OperatorID:   req.GetOperatorId(),
		Username:     req.GetUsername(),
		Operation:    req.GetOperation(),
		Method:       req.GetMethod(),
		Path:         req.GetPath(),
		ClientIP:     req.GetClientIp(),
		StatusCode:   req.GetStatusCode(),
		LatencyMs:    req.GetLatencyMs(),
		ErrorMessage: req.GetErrorMessage(),
		TraceID:      req.GetTraceId(),
	}); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

func (s *IamService) ListOperationLogs(ctx context.Context, req *iamv1.ListOperationLogsRequest) (*iamv1.ListOperationLogsReply, error) {
	params := &biz.ListOperationLogsParams{
		Username:  req.GetUsername(),
		Operation: req.GetOperation(),
		TraceID:   req.GetTraceId(),
		Page:      int(req.GetPage()),
		PageSize:  int(req.GetPageSize()),
	}
	if req.StatusCode != nil {
		sc := req.GetStatusCode()
		params.StatusCode = &sc
	}
	items, total, err := s.uc.ListOperationLogs(ctx, params)
	if err != nil {
		return nil, err
	}
	pbItems := make([]*iamv1.OperationLogInfo, 0, len(items))
	for _, l := range items {
		pbItems = append(pbItems, &iamv1.OperationLogInfo{
			Id:           l.ID,
			OperatorId:   l.OperatorID,
			Username:     l.Username,
			Operation:    l.Operation,
			Method:       l.Method,
			Path:         l.Path,
			ClientIp:     l.ClientIP,
			StatusCode:   l.StatusCode,
			LatencyMs:    l.LatencyMs,
			ErrorMessage: l.ErrorMessage,
			TraceId:      l.TraceID,
			CreatedAt:    l.CreatedAt.Format(time.RFC3339),
		})
	}
	return &iamv1.ListOperationLogsReply{Items: pbItems, Total: total}, nil
}

// === 8. 部门 / 组织管理 ===

func (s *IamService) ListDepartments(ctx context.Context, req *iamv1.ListDepartmentsRequest) (*iamv1.DepartmentTreeReply, error) {
	params := &biz.ListDepartmentsParams{Keyword: req.GetKeyword()}
	if req.Status != nil {
		st := int8(req.GetStatus())
		params.Status = &st
	}
	items, err := s.uc.ListDepartments(ctx, params)
	if err != nil {
		return nil, err
	}
	return &iamv1.DepartmentTreeReply{Items: toProtoDepartments(items)}, nil
}

func (s *IamService) CreateDepartment(ctx context.Context, req *iamv1.CreateDepartmentRequest) (*iamv1.DepartmentInfo, error) {
	d, err := s.uc.CreateDepartment(ctx, &biz.Department{
		ParentID: req.GetParentId(),
		Name:     req.GetName(),
		Code:     req.GetCode(),
		Leader:   req.GetLeader(),
		Phone:    req.GetPhone(),
		Email:    req.GetEmail(),
		Sort:     req.GetSort(),
		Status:   int8(req.GetStatus()),
		Remark:   req.GetRemark(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoDepartment(d), nil
}

func (s *IamService) UpdateDepartment(ctx context.Context, req *iamv1.UpdateDepartmentRequest) (*iamv1.DepartmentInfo, error) {
	d, err := s.uc.UpdateDepartment(ctx, &biz.Department{
		ID:       req.GetId(),
		ParentID: req.GetParentId(),
		Name:     req.GetName(),
		Code:     req.GetCode(),
		Leader:   req.GetLeader(),
		Phone:    req.GetPhone(),
		Email:    req.GetEmail(),
		Sort:     req.GetSort(),
		Status:   int8(req.GetStatus()),
		Remark:   req.GetRemark(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoDepartment(d), nil
}

func (s *IamService) DeleteDepartment(ctx context.Context, req *iamv1.IDRequest) (*iamv1.EmptyReply, error) {
	if err := s.uc.DeleteDepartment(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &iamv1.EmptyReply{}, nil
}

// === Proto 转换器 ===

func toProtoUser(u *biz.User) *iamv1.UserInfo {
	if u == nil {
		return nil
	}
	return &iamv1.UserInfo{
		Id:            u.ID,
		Username:      u.Username,
		Nickname:      u.Nickname,
		Avatar:        u.Avatar,
		Phone:         u.Phone,
		Email:         u.Email,
		Status:        int32(u.Status),
		DefaultRoleId: u.DefaultRoleID,
		DeptId:        u.DeptID,
		DeptName:      u.DeptName,
		Remark:        u.Remark,
		Roles:         u.Roles,
		RoleIds:       u.RoleIDs,
		RoleNames:     u.RoleNames,
		CreatedAt:     u.CreatedAt.Format(time.RFC3339),
	}
}

func toProtoRole(r *biz.Role) *iamv1.RoleInfo {
	if r == nil {
		return nil
	}
	return &iamv1.RoleInfo{
		Id:            r.ID,
		ParentId:      r.ParentID,
		Code:          r.Code,
		Name:          r.Name,
		DefaultRouter: r.DefaultRouter,
		DataScope:     r.DataScope,
		ScopeIds:      r.ScopeIDs,
		Sort:          r.Sort,
		Status:        int32(r.Status),
		Remark:        r.Remark,
		Children:      toProtoRoles(r.Children),
	}
}

func toProtoRoles(items []*biz.Role) []*iamv1.RoleInfo {
	if len(items) == 0 {
		return nil
	}
	res := make([]*iamv1.RoleInfo, 0, len(items))
	for _, r := range items {
		res = append(res, toProtoRole(r))
	}
	return res
}

func toProtoMenu(m *biz.Menu) *iamv1.MenuInfo {
	if m == nil {
		return nil
	}
	return &iamv1.MenuInfo{
		Id:        m.ID,
		ParentId:  m.ParentID,
		Type:      int32(m.Type),
		Name:      m.Name,
		Path:      m.Path,
		Component: m.Component,
		Redirect:  m.Redirect,
		Title:     m.Title,
		Icon:      m.Icon,
		PermsCode: m.PermsCode,
		Sort:      m.Sort,
		Hidden:    m.Hidden,
		KeepAlive: m.KeepAlive,
		Status:    int32(m.Status),
		Children:  toProtoMenus(m.Children),
	}
}

func toProtoMenus(items []*biz.Menu) []*iamv1.MenuInfo {
	if len(items) == 0 {
		return nil
	}
	res := make([]*iamv1.MenuInfo, 0, len(items))
	for _, m := range items {
		res = append(res, toProtoMenu(m))
	}
	return res
}

func toProtoApi(a *biz.Api) *iamv1.ApiInfo {
	if a == nil {
		return nil
	}
	return &iamv1.ApiInfo{
		Id:          a.ID,
		Group:       a.Group,
		Operation:   a.Operation,
		Method:      a.Method,
		Path:        a.Path,
		Description: a.Description,
	}
}

func toProtoDepartment(d *biz.Department) *iamv1.DepartmentInfo {
	if d == nil {
		return nil
	}
	return &iamv1.DepartmentInfo{
		Id:       d.ID,
		ParentId: d.ParentID,
		Name:     d.Name,
		Code:     d.Code,
		Leader:   d.Leader,
		Phone:    d.Phone,
		Email:    d.Email,
		Sort:     d.Sort,
		Status:   int32(d.Status),
		Remark:   d.Remark,
		Children: toProtoDepartments(d.Children),
	}
}

func toProtoDepartments(items []*biz.Department) []*iamv1.DepartmentInfo {
	if len(items) == 0 {
		return nil
	}
	res := make([]*iamv1.DepartmentInfo, 0, len(items))
	for _, d := range items {
		res = append(res, toProtoDepartment(d))
	}
	return res
}
