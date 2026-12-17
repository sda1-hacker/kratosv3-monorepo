package biz

import (
	"context"
	"log/slog"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	"kratosv3-monorepo/app/iam/internal/conf"
	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/protobuf/types/known/durationpb"
)

type mockIamRepo struct {
	IamRepo
	users            map[int64]*User
	roles            map[int64]*Role
	tokenVers        map[int64]int64
	userRoles        map[int64][]*Role
	roleOps          map[int64][]string
	allMenus         []*Menu
	roleMenus        map[int64][]*Menu
	apis             []*Api
	roleChildren     map[int64]int
	roleUsers        map[int64]int
	activeRoleUsers  map[string]int
	menuChildren     map[int64]int
	depts            map[int64]*Department
	deptChildren     map[int64]int
	deptActiveChild  map[int64]int
	deptUsers        map[int64]int
	opLogs           []*OperationLog
	loginFailCounts  map[string]int
	loginLockedUntil map[string]time.Time
	captchas         map[string]string
}

func (m *mockIamRepo) FindUserByUsername(_ context.Context, username string) (*User, error) {
	for _, u := range m.users {
		if strings.EqualFold(u.Username, username) {
			return u, nil
		}
	}
	return nil, ErrUserNotFound
}

func (m *mockIamRepo) FindUserByID(_ context.Context, id int64) (*User, error) {
	if u, ok := m.users[id]; ok {
		return u, nil
	}
	return nil, ErrUserNotFound
}

func (m *mockIamRepo) CreateUser(_ context.Context, u *User, _ []int64) (*User, error) {
	if m.users == nil {
		m.users = make(map[int64]*User)
	}
	cp := *u
	if cp.ID == 0 {
		cp.ID = int64(len(m.users) + 1)
	}
	m.users[cp.ID] = &cp
	return &cp, nil
}

func (m *mockIamRepo) UpdateUser(_ context.Context, u *User) (*User, error) {
	existing, ok := m.users[u.ID]
	if !ok {
		return nil, ErrUserNotFound
	}
	cp := *existing
	cp.Nickname = u.Nickname
	cp.DeptID = u.DeptID
	m.users[u.ID] = &cp
	return &cp, nil
}
func (m *mockIamRepo) UpdateUserPassword(_ context.Context, _ int64, _ string) error { return nil }
func (m *mockIamRepo) ListUsers(_ context.Context, params *ListUsersParams) ([]*User, int64, error) {
	var out []*User
	for _, u := range m.users {
		if params != nil && params.Operator != nil && !isUnrestrictedOperator(params.Operator) {
			switch params.Operator.DataScope {
			case DataScopeCustom:
				if u.DeptID == 0 || !slices.Contains(params.Operator.ScopeIDs, u.DeptID) {
					continue
				}
			default:
				if u.ID != params.Operator.UserID {
					continue
				}
			}
		}
		out = append(out, u)
	}
	return out, int64(len(out)), nil
}

func (m *mockIamRepo) SoftDeleteUser(_ context.Context, _ int64) error          { return nil }
func (m *mockIamRepo) UpdateUserStatus(_ context.Context, _ int64, _ int8) error { return nil }
func (m *mockIamRepo) UpdateUserProfile(_ context.Context, u *User) (*User, error) {
	existing, ok := m.users[u.ID]
	if !ok {
		return nil, ErrUserNotFound
	}
	cp := *existing
	cp.Nickname = u.Nickname
	cp.Avatar = u.Avatar
	cp.Phone = u.Phone
	cp.Email = u.Email
	m.users[u.ID] = &cp
	return &cp, nil
}
func (m *mockIamRepo) AssignUserRoles(_ context.Context, _ int64, _ []int64) error { return nil }
func (m *mockIamRepo) GetTokenVersion(_ context.Context, userID int64) (int64, error) {
	return m.tokenVers[userID], nil
}
func (m *mockIamRepo) GetUserRoles(_ context.Context, userID int64) ([]*Role, error) {
	return m.userRoles[userID], nil
}
func (m *mockIamRepo) GetUserDeptID(_ context.Context, userID int64) (int64, error) {
	if u, ok := m.users[userID]; ok {
		return u.DeptID, nil
	}
	return 0, ErrUserNotFound
}
func (m *mockIamRepo) GetRoleOperations(_ context.Context, roleID int64) ([]string, error) {
	return m.roleOps[roleID], nil
}
func (m *mockIamRepo) FindRoleByID(_ context.Context, id int64) (*Role, error) {
	if r, ok := m.roles[id]; ok {
		return r, nil
	}
	return nil, ErrRoleNotFound
}
func (m *mockIamRepo) ListRoles(_ context.Context, _ *ListRolesParams) ([]*Role, error) {
	out := make([]*Role, 0, len(m.roles))
	for _, r := range m.roles {
		out = append(out, r)
	}
	return out, nil
}
func (m *mockIamRepo) CreateRole(_ context.Context, r *Role) (*Role, error)           { return r, nil }
func (m *mockIamRepo) UpdateRole(_ context.Context, r *Role) (*Role, error)           { return r, nil }
func (m *mockIamRepo) DeleteRole(_ context.Context, _ int64) error                    { return nil }
func (m *mockIamRepo) AssignRoleMenus(_ context.Context, _ int64, _ []int64) error    { return nil }
func (m *mockIamRepo) AssignRoleApis(_ context.Context, _ int64, _ []int64) error     { return nil }
func (m *mockIamRepo) ListApis(_ context.Context, _ *ListApisParams) ([]*Api, int64, error) {
	return m.apis, int64(len(m.apis)), nil
}
func (m *mockIamRepo) CountRoleChildren(_ context.Context, roleID int64) (int, error) {
	return m.roleChildren[roleID], nil
}
func (m *mockIamRepo) CountRoleUsers(_ context.Context, roleID int64) (int, error) {
	return m.roleUsers[roleID], nil
}
func (m *mockIamRepo) CountActiveUsersByRoleCode(_ context.Context, roleCode string) (int, error) {
	return m.activeRoleUsers[roleCode], nil
}
func (m *mockIamRepo) ListAllMenus(_ context.Context, enabledOnly bool) ([]*Menu, error) {
	var out []*Menu
	for _, item := range m.allMenus {
		if enabledOnly && item.Status != 1 {
			continue
		}
		out = append(out, item)
	}
	return out, nil
}
func (m *mockIamRepo) ListMenusByRoleIDs(_ context.Context, roleIDs []int64) ([]*Menu, error) {
	seen := make(map[int64]struct{})
	var out []*Menu
	for _, rid := range roleIDs {
		for _, item := range m.roleMenus[rid] {
			if item.Status != 1 {
				continue
			}
			if _, ok := seen[item.ID]; !ok {
				seen[item.ID] = struct{}{}
				out = append(out, item)
			}
		}
	}
	return out, nil
}
func (m *mockIamRepo) CountMenuChildren(_ context.Context, menuID int64) (int, error) {
	return m.menuChildren[menuID], nil
}
func (m *mockIamRepo) UpdateMenu(_ context.Context, menu *Menu) (*Menu, error) { return menu, nil }
func (m *mockIamRepo) DeleteMenu(_ context.Context, _ int64) error             { return nil }
func (m *mockIamRepo) FindDepartmentByID(_ context.Context, id int64) (*Department, error) {
	if d, ok := m.depts[id]; ok {
		return d, nil
	}
	return nil, ErrDeptNotFound
}
func (m *mockIamRepo) ListDepartments(_ context.Context, _ *ListDepartmentsParams) ([]*Department, error) {
	out := make([]*Department, 0, len(m.depts))
	for _, d := range m.depts {
		out = append(out, d)
	}
	return out, nil
}
func (m *mockIamRepo) CreateDepartment(_ context.Context, d *Department) (*Department, error) { return d, nil }
func (m *mockIamRepo) UpdateDepartment(_ context.Context, d *Department) (*Department, error) { return d, nil }
func (m *mockIamRepo) DeleteDepartment(_ context.Context, _ int64) error                      { return nil }
func (m *mockIamRepo) CountDepartmentChildren(_ context.Context, deptID int64) (int, error) {
	return m.deptChildren[deptID], nil
}
func (m *mockIamRepo) CountActiveDepartmentChildren(_ context.Context, deptID int64) (int, error) {
	return m.deptActiveChild[deptID], nil
}
func (m *mockIamRepo) CountDepartmentUsers(_ context.Context, deptID int64) (int, error) {
	return m.deptUsers[deptID], nil
}
func (m *mockIamRepo) ListOperationLogs(_ context.Context, params *ListOperationLogsParams) ([]*OperationLog, int64, error) {
	var out []*OperationLog
	for _, l := range m.opLogs {
		if params != nil && params.Operator != nil && !isUnrestrictedOperator(params.Operator) {
			switch params.Operator.DataScope {
			case DataScopeCustom:
				u, ok := m.users[l.OperatorID]
				if !ok || u.DeptID == 0 || !slices.Contains(params.Operator.ScopeIDs, u.DeptID) {
					continue
				}
			default:
				if l.OperatorID != params.Operator.UserID {
					continue
				}
			}
		}
		out = append(out, l)
	}
	return out, int64(len(out)), nil
}

func (m *mockIamRepo) IsLoginLocked(_ context.Context, username string) (bool, time.Duration, error) {
	if until, ok := m.loginLockedUntil[username]; ok && time.Now().Before(until) {
		return true, time.Until(until), nil
	}
	return false, 0, nil
}
func (m *mockIamRepo) RecordLoginFailure(_ context.Context, username string, maxFailures int, lockDuration time.Duration) (bool, error) {
	if m.loginFailCounts == nil {
		m.loginFailCounts = make(map[string]int)
	}
	if m.loginLockedUntil == nil {
		m.loginLockedUntil = make(map[string]time.Time)
	}
	m.loginFailCounts[username]++
	if m.loginFailCounts[username] >= maxFailures {
		m.loginLockedUntil[username] = time.Now().Add(lockDuration)
		delete(m.loginFailCounts, username)
		return true, nil
	}
	return false, nil
}
func (m *mockIamRepo) ClearLoginFailures(_ context.Context, username string) error {
	delete(m.loginFailCounts, username)
	delete(m.loginLockedUntil, username)
	return nil
}
func (m *mockIamRepo) SaveCaptcha(_ context.Context, id, answer string, _ time.Duration) error {
	if m.captchas == nil {
		m.captchas = make(map[string]string)
	}
	m.captchas[id] = answer
	return nil
}
func (m *mockIamRepo) ConsumeCaptcha(_ context.Context, id string) (string, error) {
	val := m.captchas[id]
	delete(m.captchas, id)
	return val, nil
}

func TestBuildMenuTree(t *testing.T) {
	flat := []*Menu{
		{ID: 3, ParentID: 1, Sort: 20, Title: "角色管理"},
		{ID: 2, ParentID: 1, Sort: 10, Title: "用户管理"},
		{ID: 1, ParentID: 0, Sort: 100, Title: "系统管理"},
		{ID: 10, ParentID: 0, Sort: 1, Title: "工作台"},
	}
	tree := BuildMenuTree(flat)
	if len(tree) != 2 {
		t.Fatalf("expected 2 root nodes, got %d", len(tree))
	}
	if tree[0].ID != 10 || tree[1].ID != 1 {
		t.Fatalf("unexpected root order: %d, %d", tree[0].ID, tree[1].ID)
	}
	if len(tree[1].Children) != 2 || tree[1].Children[0].ID != 2 || tree[1].Children[1].ID != 3 {
		t.Fatalf("unexpected children order under system dir: %+v", tree[1].Children)
	}
}

func TestBuildRoleTree(t *testing.T) {
	flat := []*Role{
		{ID: 2, ParentID: 1, Code: "wh_mgr", Sort: 2},
		{ID: 1, ParentID: 0, Code: "super_admin", Sort: 1},
		{ID: 3, ParentID: 2, Code: "wh_op", Sort: 1},
	}
	tree := BuildRoleTree(flat)
	if len(tree) != 1 || tree[0].ID != 1 {
		t.Fatalf("expected single root super_admin, got %+v", tree)
	}
	if len(tree[0].Children) != 1 || len(tree[0].Children[0].Children) != 1 {
		t.Fatalf("expected 3-level role hierarchy, got %+v", tree[0])
	}
}

func TestResolveDataScopeMerge(t *testing.T) {
	uc := NewIamUseCase(&mockIamRepo{}, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	scope, ids, err := uc.resolveDataScope(context.Background(), 0, 0, []*Role{
		{ID: 1, Code: "op1", DataScope: DataScopeCustom, ScopeIDs: []int64{3, 1}, Status: 1},
		{ID: 2, Code: "op2", DataScope: DataScopeCustom, ScopeIDs: []int64{2, 3}, Status: 1},
		{ID: 3, Code: "disabled_all", DataScope: DataScopeAll, Status: 0},
	})
	if err != nil || scope != DataScopeCustom || !slices.Equal(ids, []int64{1, 2, 3}) {
		t.Fatalf("expected CUSTOM [1 2 3], got %s %v err=%v", scope, ids, err)
	}

	scopeAll, idsAll, err := uc.resolveDataScope(context.Background(), 0, 0, []*Role{
		{ID: 1, Code: "op1", DataScope: DataScopeCustom, ScopeIDs: []int64{1}, Status: 1},
		{ID: 2, Code: "mgr", DataScope: DataScopeAll, Status: 1},
	})
	if err != nil || scopeAll != DataScopeAll || idsAll != nil {
		t.Fatalf("expected ALL nil, got %s %v err=%v", scopeAll, idsAll, err)
	}
}

func TestCheckAuth(t *testing.T) {
	repo := &mockIamRepo{
		tokenVers: map[int64]int64{1: 2, 2: 1},
		userRoles: map[int64][]*Role{
			1: {{ID: 10, Code: SuperAdminRoleCode, DataScope: DataScopeAll, Status: 1}},
			2: {
				{ID: 20, Code: "operator", DataScope: DataScopeCustom, ScopeIDs: []int64{101, 102}, Status: 1},
				{ID: 21, Code: "disabled_role", DataScope: DataScopeAll, Status: 0},
			},
		},
		roleOps: map[int64][]string{
			20: {bffv1.OperationAuthServiceListUsers},
		},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx := context.Background()

	res, err := uc.CheckAuth(ctx, 1, 1, bffv1.OperationAuthServiceListUsers)
	if err != nil || res.Allowed || res.DenyReason != "TOKEN_REVOKED" {
		t.Fatalf("expected TOKEN_REVOKED, got %+v err=%v", res, err)
	}

	res, err = uc.CheckAuth(ctx, 1, 2, bffv1.OperationAuthServiceDeleteUser)
	if err != nil || !res.Allowed || res.DataScope != DataScopeAll {
		t.Fatalf("expected super_admin allowed ALL, got %+v err=%v", res, err)
	}

	res, err = uc.CheckAuth(ctx, 2, 1, bffv1.OperationAuthServiceGetMyMenus)
	if err != nil || !res.Allowed || res.DataScope != DataScopeCustom || !slices.Equal(res.ScopeIDs, []int64{101, 102}) {
		t.Fatalf("expected self-service allowed with CUSTOM [101 102], got %+v err=%v", res, err)
	}

	res, err = uc.CheckAuth(ctx, 2, 1, bffv1.OperationAuthServiceListUsers)
	if err != nil || !res.Allowed {
		t.Fatalf("expected authorized op allowed, got %+v err=%v", res, err)
	}

	res, err = uc.CheckAuth(ctx, 2, 1, bffv1.OperationAuthServiceDeleteUser)
	if err != nil || res.Allowed || res.DenyReason != "PERMISSION_DENIED" {
		t.Fatalf("expected PERMISSION_DENIED, got %+v err=%v", res, err)
	}
}

func TestGetUserMenuTree(t *testing.T) {
	dir := &Menu{ID: 1, ParentID: 0, Type: MenuTypeDir, Title: "系统管理", Status: 1, Sort: 1}
	page := &Menu{ID: 2, ParentID: 1, Type: MenuTypePage, Title: "用户管理", Status: 1, Sort: 1}
	btn := &Menu{ID: 3, ParentID: 2, Type: MenuTypeButton, Title: "新增用户", PermsCode: "iam:user:create", Status: 1, Sort: 1}

	repo := &mockIamRepo{
		userRoles: map[int64][]*Role{
			2: {{ID: 20, Code: "operator", Status: 1}},
		},
		roleMenus: map[int64][]*Menu{
			20: {dir, page, btn},
		},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	tree, perms, err := uc.GetUserMenuTree(context.Background(), 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tree) != 1 || len(tree[0].Children) != 1 || len(tree[0].Children[0].Children) != 0 {
		t.Fatalf("expected dir -> page with no button child, got %+v", tree)
	}
	if !slices.Equal(perms, []string{"iam:user:create"}) {
		t.Fatalf("expected perms [iam:user:create], got %v", perms)
	}
}

func TestSafetyGuardrails(t *testing.T) {
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "admin", Status: 1, Roles: []string{SuperAdminRoleCode}},
			2: {ID: 2, Username: "op", Status: 1, Roles: []string{"operator"}},
		},
		roles: map[int64]*Role{
			1: {ID: 1, ParentID: 0, Code: SuperAdminRoleCode, Name: "超级管理员", Status: 1},
			2: {ID: 2, ParentID: 1, Code: "mgr", Name: "经理", Status: 1},
			3: {ID: 3, ParentID: 2, Code: "op", Name: "操作员", Status: 1},
		},
		allMenus: []*Menu{
			{ID: 1, ParentID: 0, Title: "系统管理"},
			{ID: 2, ParentID: 1, Title: "用户管理"},
			{ID: 3, ParentID: 2, Title: "新增按钮"},
		},
		activeRoleUsers: map[string]int{SuperAdminRoleCode: 1},
		roleChildren:    map[int64]int{2: 1},
		roleUsers:       map[int64]int{3: 2},
		menuChildren:    map[int64]int{1: 1},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// 1. 禁止管理员删除/禁用自己
	selfCtx := auth.WithOperator(context.Background(), &auth.Operator{UserID: 2, Username: "op"})
	if err := uc.DeleteUser(selfCtx, 2); err == nil {
		t.Fatalf("expected self-delete to be blocked")
	}
	if err := uc.SetUserStatus(selfCtx, 2, 0); err == nil {
		t.Fatalf("expected self-disable to be blocked")
	}

	// 2. 禁止删除/禁用/移除角色最后一名启用中的超级管理员
	otherAdminCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    99,
		Username:  "other",
		Roles:     []string{SuperAdminRoleCode},
		DataScope: DataScopeAll,
	})
	if err := uc.DeleteUser(otherAdminCtx, 1); err == nil {
		t.Fatalf("expected deleting last super_admin user to be blocked")
	}
	if err := uc.SetUserStatus(otherAdminCtx, 1, 0); err == nil {
		t.Fatalf("expected disabling last super_admin user to be blocked")
	}
	if err := uc.AssignUserRoles(otherAdminCtx, 1, []int64{2}); err == nil {
		t.Fatalf("expected stripping super_admin role from last super_admin to be blocked")
	}
	if err := uc.AssignUserRoles(otherAdminCtx, 1, []int64{1, 2}); err != nil {
		t.Fatalf("expected keeping super_admin role while adding another role to succeed, got %v", err)
	}

	// 3. 禁止删除、禁用或裁剪内置 super_admin 角色权限
	if err := uc.DeleteRole(otherAdminCtx, 1); err == nil {
		t.Fatalf("expected deleting super_admin role to be blocked")
	}
	if _, err := uc.UpdateRole(otherAdminCtx, &Role{ID: 1, Name: "超管", Status: 0}); err == nil {
		t.Fatalf("expected disabling super_admin role to be blocked")
	}
	if err := uc.AssignRoleMenus(otherAdminCtx, 1, []int64{1}); err == nil {
		t.Fatalf("expected modifying super_admin role menus to be blocked")
	}
	if err := uc.AssignRoleApis(otherAdminCtx, 1, []int64{1}); err == nil {
		t.Fatalf("expected modifying super_admin role apis to be blocked")
	}

	// 4. 禁止删除存在子角色或仍绑定用户的角色
	if err := uc.DeleteRole(otherAdminCtx, 2); err == nil {
		t.Fatalf("expected deleting role with child roles to be blocked")
	}
	if err := uc.DeleteRole(otherAdminCtx, 3); err == nil {
		t.Fatalf("expected deleting role with bound users to be blocked")
	}

	// 5. 角色树 & 菜单树防环校验（不能挂到自身或子孙节点下）
	if _, err := uc.UpdateRole(otherAdminCtx, &Role{ID: 1, ParentID: 3, Name: "超管", Status: 1}); err == nil {
		t.Fatalf("expected role cycle (1 -> 3 -> 2 -> 1) to be blocked")
	}
	if _, err := uc.UpdateMenu(otherAdminCtx, &Menu{ID: 1, ParentID: 3, Title: "系统管理"}); err == nil {
		t.Fatalf("expected menu cycle (1 -> 3 -> 2 -> 1) to be blocked")
	}

	// 6. 禁止删除存在子节点的菜单
	if err := uc.DeleteMenu(otherAdminCtx, 1); err == nil {
		t.Fatalf("expected deleting menu with children to be blocked")
	}
}

func TestLoginAccountLockout(t *testing.T) {
	hashed, _ := bcrypt.GenerateFromPassword([]byte("Correct@123"), bcrypt.MinCost)
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "alice", PasswordHash: string(hashed), Status: 1, TokenVersion: 1, Roles: []string{"op"}},
		},
	}
	authCfg := &conf.Auth{
		JwtSecret:         "test-secret",
		AccessTtl:         durationpb.New(time.Hour),
		RefreshTtl:        durationpb.New(24 * time.Hour),
		LoginMaxFailures:  3,
		LoginLockDuration: durationpb.New(15 * time.Minute),
	}
	uc := NewIamUseCase(repo, authCfg, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx := context.Background()

	// 连续输错 2 次返回 401，第 3 次触发账号锁定返回 429
	for i := 0; i < 2; i++ {
		if _, _, err := uc.Login(ctx, "alice", "wrong", "", ""); err == nil || kerrors.Code(err) != 401 {
			t.Fatalf("attempt %d expected 401, got %v", i+1, err)
		}
	}
	if _, _, err := uc.Login(ctx, "alice", "wrong", "", ""); err == nil || kerrors.Code(err) != 429 {
		t.Fatalf("3rd failed attempt expected 429 ACCOUNT_LOCKED, got %v", err)
	}
	// 锁定期间即使输入正确密码也应被拒（429）
	if _, _, err := uc.Login(ctx, "alice", "Correct@123", "", ""); err == nil || kerrors.Code(err) != 429 {
		t.Fatalf("login during lockout expected 429, got %v", err)
	}

	// 解除锁定后登录成功并清空失败计数
	_ = repo.ClearLoginFailures(ctx, "alice")
	pair, u, err := uc.Login(ctx, "alice", "Correct@123", "", "")
	if err != nil || pair.AccessToken == "" || u.Username != "alice" {
		t.Fatalf("expected successful login after unlock, got err=%v", err)
	}
}

func TestCaptchaFlowAndOneTimeConsume(t *testing.T) {
	hashed, _ := bcrypt.GenerateFromPassword([]byte("Correct@123"), bcrypt.MinCost)
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "alice", PasswordHash: string(hashed), Status: 1, TokenVersion: 1, Roles: []string{"op"}},
		},
	}
	authCfg := &conf.Auth{
		JwtSecret:      "test-secret",
		AccessTtl:      durationpb.New(time.Hour),
		RefreshTtl:     durationpb.New(24 * time.Hour),
		CaptchaEnabled: true,
		CaptchaTtl:     durationpb.New(2 * time.Minute),
	}
	uc := NewIamUseCase(repo, authCfg, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx := context.Background()

	// 1. 生成 4 位数字图形验证码
	capInfo, err := uc.GetCaptcha(ctx)
	if err != nil || !capInfo.Enabled || capInfo.CaptchaID == "" || capInfo.CaptchaLength != 4 {
		t.Fatalf("unexpected captcha info: %+v err=%v", capInfo, err)
	}
	if len(capInfo.PicBase64) < 50 || capInfo.PicBase64[:22] != "data:image/png;base64," {
		t.Fatalf("expected PNG base64 data URI, got prefix %q", capInfo.PicBase64[:min(25, len(capInfo.PicBase64))])
	}
	answer := repo.captchas[capInfo.CaptchaID]
	if len(answer) != 4 {
		t.Fatalf("expected 4-digit answer, got %q", answer)
	}

	// 2. 输错验证码 -> 400 并立即消费销毁（防重放：再用正确答案重试也必须失败）
	wrongCode := "0000"
	if answer == wrongCode {
		wrongCode = "9999"
	}
	if _, _, err := uc.Login(ctx, "alice", "Correct@123", capInfo.CaptchaID, wrongCode); err == nil || kerrors.Code(err) != 400 {
		t.Fatalf("expected 400 on wrong captcha, got %v", err)
	}
	if _, _, err := uc.Login(ctx, "alice", "Correct@123", capInfo.CaptchaID, answer); err == nil || kerrors.Code(err) != 400 {
		t.Fatalf("expected 400 on replayed captcha after failure, got %v", err)
	}

	// 3. 重新获取验证码并输入正确答案 -> 登录成功
	capInfo2, err := uc.GetCaptcha(ctx)
	if err != nil {
		t.Fatalf("second GetCaptcha failed: %v", err)
	}
	answer2 := repo.captchas[capInfo2.CaptchaID]
	pair, u, err := uc.Login(ctx, "alice", "Correct@123", capInfo2.CaptchaID, answer2)
	if err != nil || pair.AccessToken == "" || u.Username != "alice" {
		t.Fatalf("expected login to succeed with valid captcha, got err=%v", err)
	}
}

func TestDepartmentTreeAndDataScopeResolution(t *testing.T) {
	repo := &mockIamRepo{
		users: map[int64]*User{
			10: {ID: 10, Username: "mgr", DeptID: 2, Status: 1},
			11: {ID: 11, Username: "staff", DeptID: 4, Status: 1},
		},
		tokenVers: map[int64]int64{10: 1, 11: 1},
		userRoles: map[int64][]*Role{
			10: {{ID: 2, Code: "dept_mgr", Status: 1, DataScope: DataScopeDeptAndChild}},
			11: {{ID: 3, Code: "dept_staff", Status: 1, DataScope: DataScopeDept}},
		},
		roleOps: map[int64][]string{
			2: {"/api.bff.v1.TodoService/ListTodos"},
			3: {"/api.bff.v1.TodoService/ListTodos"},
		},
		depts: map[int64]*Department{
			1: {ID: 1, ParentID: 0, Name: "总部", Sort: 1, Status: 1},
			2: {ID: 2, ParentID: 1, Name: "研发中心", Sort: 10, Status: 1},
			3: {ID: 3, ParentID: 1, Name: "运营中心", Sort: 20, Status: 1},
			4: {ID: 4, ParentID: 2, Name: "后端组", Sort: 1, Status: 1},
		},
		deptChildren: map[int64]int{1: 2, 2: 1},
		deptUsers:    map[int64]int{4: 1},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx := context.Background()

	// 1. DEPT_AND_CHILD 自动展开本部门(2)及子部门(4)
	res, err := uc.CheckAuth(ctx, 10, 1, "/api.bff.v1.TodoService/ListTodos")
	if err != nil || !res.Allowed || res.DataScope != DataScopeCustom || !slices.Equal(res.ScopeIDs, []int64{2, 4}) {
		t.Fatalf("expected CUSTOM [2,4] for DEPT_AND_CHILD, got %+v err=%v", res, err)
	}

	// 2. DEPT 仅展开本部门(4)
	res2, err := uc.CheckAuth(ctx, 11, 1, "/api.bff.v1.TodoService/ListTodos")
	if err != nil || !res2.Allowed || res2.DataScope != DataScopeCustom || !slices.Equal(res2.ScopeIDs, []int64{4}) {
		t.Fatalf("expected CUSTOM [4] for DEPT, got %+v err=%v", res2, err)
	}

	// 3. 部门防环与存在子部门/用户时禁止删除
	if _, err := uc.UpdateDepartment(ctx, &Department{ID: 1, ParentID: 4, Name: "总部"}); err == nil {
		t.Fatalf("expected department cycle (1 -> 4 -> 2 -> 1) to be blocked")
	}
	if err := uc.DeleteDepartment(ctx, 2); err == nil {
		t.Fatalf("expected deleting department with children to be blocked")
	}
	if err := uc.DeleteDepartment(ctx, 4); err == nil {
		t.Fatalf("expected deleting department with bound users to be blocked")
	}
	// 4. CreateUser / UpdateUser 传入不存在的部门 ID 必须拒绝
	if _, err := uc.CreateUser(ctx, &User{Username: "baddept", DeptID: 999}, "Pass@123", nil); err == nil {
		t.Fatalf("expected CreateUser with non-existent dept_id to fail")
	}
	if _, err := uc.UpdateUser(ctx, &User{ID: 10, DeptID: 999}); err == nil {
		t.Fatalf("expected UpdateUser with non-existent dept_id to fail")
	}
}

func TestGetProfileFiltersDisabledRolesAndResolvesDefaultRouter(t *testing.T) {
	repo := &mockIamRepo{
		users: map[int64]*User{
			5: {ID: 5, Username: "bob", DefaultRoleID: 3, RoleIDs: []int64{2, 3}, Roles: []string{"disabled_role", "active_role"}, Status: 1, DeptID: 2},
		},
		userRoles: map[int64][]*Role{
			5: {
				{ID: 2, Code: "disabled_role", Status: 0, DefaultRouter: "/disabled"},
				{ID: 3, Code: "active_role", Status: 1, DefaultRouter: "/system/dept"},
			},
		},
		roleOps: map[int64][]string{
			2: {"/api.disabled/Op"},
			3: {"/api.active/Op"},
		},
		roleMenus: map[int64][]*Menu{
			3: {{ID: 1, ParentID: 0, Type: MenuTypePage, Path: "/system/dept", Status: 1}},
		},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	_, _, _, ops, defaultRouter, err := uc.GetProfile(context.Background(), 5)
	if err != nil {
		t.Fatalf("GetProfile failed: %v", err)
	}
	if slices.Contains(ops, "/api.disabled/Op") || !slices.Contains(ops, "/api.active/Op") {
		t.Fatalf("expected only active role ops, got %v", ops)
	}
	if defaultRouter != "/system/dept" {
		t.Fatalf("expected defaultRouter=/system/dept, got %q", defaultRouter)
	}
	// 自服务修改资料不覆盖 DeptID
	updated, err := uc.UpdateProfile(context.Background(), 5, "Bob 新昵称", "", "13800138000", "bob@example.com")
	if err != nil || updated.Nickname != "Bob 新昵称" || updated.DeptID != 2 {
		t.Fatalf("expected UpdateProfile to preserve DeptID=2, got %+v err=%v", updated, err)
	}
}

func TestRegisterRequiresNickname(t *testing.T) {
	repo := &mockIamRepo{users: make(map[int64]*User)}
	uc := NewIamUseCase(repo, &conf.Auth{CaptchaEnabled: false}, slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx := context.Background()

	if _, err := uc.Register(ctx, "newuser", "Pass@123", "", "", ""); err == nil {
		t.Fatalf("expected Register with empty nickname to fail")
	}
	if _, err := uc.Register(ctx, "newuser", "Pass@123", "   ", "", ""); err == nil {
		t.Fatalf("expected Register with whitespace nickname to fail")
	}
	u, err := uc.Register(ctx, "newuser", "Pass@123", " 张三 ", "", "")
	if err != nil {
		t.Fatalf("expected Register with valid nickname to succeed, got %v", err)
	}
	if u.Nickname != "张三" {
		t.Fatalf("expected trimmed nickname 张三, got %q", u.Nickname)
	}
}

func TestUserManagementDataScopeIsolation(t *testing.T) {
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "admin", DeptID: 1, Roles: []string{SuperAdminRoleCode}, Status: 1},
			2: {ID: 2, Username: "rd_mgr", DeptID: 2, Roles: []string{"rd_mgr"}, Status: 1},
			3: {ID: 3, Username: "rd_dev", DeptID: 4, Roles: []string{"rd_dev"}, Status: 1},
			4: {ID: 4, Username: "ops_emp", DeptID: 3, Roles: []string{"ops_emp"}, Status: 1},
			5: {ID: 5, Username: "rd_super", DeptID: 2, Roles: []string{SuperAdminRoleCode}, Status: 1},
		},
		roles: map[int64]*Role{
			1: {ID: 1, Code: SuperAdminRoleCode, Status: 1},
			2: {ID: 2, Code: "rd_dev", Status: 1},
		},
		depts: map[int64]*Department{
			1: {ID: 1, ParentID: 0, Name: "总部", Status: 1},
			2: {ID: 2, ParentID: 1, Name: "研发中心", Status: 1},
			3: {ID: 3, ParentID: 1, Name: "运营中心", Status: 1},
			4: {ID: 4, ParentID: 2, Name: "后端组", Status: 1},
		},
		activeRoleUsers: map[string]int{SuperAdminRoleCode: 2},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// 研发中心主管：DataScope=CUSTOM, ScopeIDs=[2, 4]（研发中心 + 后端组）
	rdCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    2,
		Username:  "rd_mgr",
		Roles:     []string{"rd_mgr"},
		DataScope: DataScopeCustom,
		ScopeIDs:  []int64{2, 4},
	})

	// 1. ListUsers 仅返回管辖部门内的用户（ID 2, 3, 5），看不到总部(1)与运营中心(4)
	list, total, err := uc.ListUsers(rdCtx, &ListUsersParams{Page: 1, PageSize: 20})
	if err != nil || total != 3 || len(list) != 3 {
		t.Fatalf("expected 3 users in RD scope, got total=%d len=%d err=%v", total, len(list), err)
	}
	for _, u := range list {
		if u.ID == 1 || u.ID == 4 {
			t.Fatalf("unexpected out-of-scope user %d (%s) leaked to rd_mgr", u.ID, u.Username)
		}
	}

	// 2. 禁止操作运营中心用户(ID=4)的编辑/禁用/重置密码/分配角色/删除
	if _, err := uc.UpdateUser(rdCtx, &User{ID: 4, Nickname: "hack", DeptID: 3}); err == nil {
		t.Fatalf("expected rd_mgr UpdateUser on ops user to be denied")
	}
	if err := uc.SetUserStatus(rdCtx, 4, 0); err == nil {
		t.Fatalf("expected rd_mgr SetUserStatus on ops user to be denied")
	}
	if err := uc.ResetPassword(rdCtx, 4, "NewPass@123"); err == nil {
		t.Fatalf("expected rd_mgr ResetPassword on ops user to be denied")
	}
	if err := uc.AssignUserRoles(rdCtx, 4, []int64{2}); err == nil {
		t.Fatalf("expected rd_mgr AssignUserRoles on ops user to be denied")
	}
	if err := uc.DeleteUser(rdCtx, 4); err == nil {
		t.Fatalf("expected rd_mgr DeleteUser on ops user to be denied")
	}

	// 3. 禁止在非管辖部门(运营中心=3)创建用户，或把下属转移到运营中心，或越权授予 super_admin
	if _, err := uc.CreateUser(rdCtx, &User{Username: "bad_ops", DeptID: 3}, "Pass@123", []int64{2}); err == nil {
		t.Fatalf("expected rd_mgr CreateUser in ops dept to be denied")
	}
	if _, err := uc.UpdateUser(rdCtx, &User{ID: 3, Nickname: "dev", DeptID: 3}); err == nil {
		t.Fatalf("expected rd_mgr transferring subordinate to ops dept to be denied")
	}
	if err := uc.AssignUserRoles(rdCtx, 3, []int64{1}); err == nil {
		t.Fatalf("expected rd_mgr granting super_admin role to be denied")
	}

	// 4. 禁止非超管操作同部门内的 super_admin 账号(ID=5)
	if err := uc.ResetPassword(rdCtx, 5, "Hack@123"); err == nil {
		t.Fatalf("expected rd_mgr ResetPassword on super_admin to be denied")
	}

	// 5. 允许在管辖部门(后端组=4)内正常管理下属与新建用户
	if _, err := uc.CreateUser(rdCtx, &User{Username: "rd_new", DeptID: 4}, "Pass@123", []int64{2}); err != nil {
		t.Fatalf("expected rd_mgr CreateUser in dept 4 to succeed, got %v", err)
	}
	if err := uc.ResetPassword(rdCtx, 3, "NewPass@123"); err != nil {
		t.Fatalf("expected rd_mgr ResetPassword on dept 4 subordinate to succeed, got %v", err)
	}

	// 6. 总部主管（DataScope=CUSTOM, ScopeIDs=[1,2,3,4]）可查看并管理研发与运营两个子部门
	hqCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    100,
		Username:  "hq_mgr",
		Roles:     []string{"hq_mgr"},
		DataScope: DataScopeCustom,
		ScopeIDs:  []int64{1, 2, 3, 4},
	})
	if err := uc.ResetPassword(hqCtx, 4, "HqPass@123"); err != nil {
		t.Fatalf("expected hq_mgr to manage ops subordinate, got %v", err)
	}
}

func TestEnterpriseOrgGuardrailsAndAntiEscalation(t *testing.T) {
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "admin", DeptID: 1, Roles: []string{SuperAdminRoleCode}, Status: 1},
			2: {ID: 2, Username: "rd_mgr", DeptID: 2, Roles: []string{"rd_mgr"}, Status: 1},
			3: {ID: 3, Username: "rd_dev", DeptID: 4, Roles: []string{"rd_dev"}, Status: 1},
			4: {ID: 4, Username: "ops_emp", DeptID: 3, Roles: []string{"ops_emp"}, Status: 1},
		},
		roles: map[int64]*Role{
			1: {ID: 1, Code: SuperAdminRoleCode, DataScope: DataScopeAll, Status: 1},
			2: {ID: 2, Code: "company_hr", DataScope: DataScopeAll, Status: 1},
			3: {ID: 3, Code: "cross_ops", DataScope: DataScopeCustom, ScopeIDs: []int64{2, 3}, Status: 1},
			4: {ID: 4, Code: "rd_dev", DataScope: DataScopeDept, Status: 1},
		},
		userRoles: map[int64][]*Role{
			2: {{ID: 10, Code: "rd_mgr", DataScope: DataScopeDeptAndChild, Status: 1}},
		},
		depts: map[int64]*Department{
			1: {ID: 1, ParentID: 0, Name: "总部", Status: 1},
			2: {ID: 2, ParentID: 1, Name: "研发中心", Status: 1},
			3: {ID: 3, ParentID: 1, Name: "运营中心", Status: 1},
			4: {ID: 4, ParentID: 2, Name: "后端组", Status: 1},
			5: {ID: 5, ParentID: 2, Name: "已停用项目组", Status: 0},
		},
		deptActiveChild: map[int64]int{2: 1},
		opLogs: []*OperationLog{
			{ID: 101, OperatorID: 1, Username: "admin", Operation: "/op/admin"},
			{ID: 102, OperatorID: 3, Username: "rd_dev", Operation: "/op/rd"},
			{ID: 103, OperatorID: 4, Username: "ops_emp", Operation: "/op/ops"},
		},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// 1. resolveDataScope 自动过滤已禁用子部门(ID=5)，仅展开启用中的 [2, 4]
	scope, ids, err := uc.resolveDataScope(context.Background(), 2, 2, repo.userRoles[2])
	if err != nil || scope != DataScopeCustom || !slices.Equal(ids, []int64{2, 4}) {
		t.Fatalf("expected active-only CUSTOM [2 4], got %s %v err=%v", scope, ids, err)
	}

	rdCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    2,
		Username:  "rd_mgr",
		Roles:     []string{"rd_mgr"},
		DeptID:    2,
		DataScope: DataScopeCustom,
		ScopeIDs:  []int64{2, 4},
	})

	// 2. 部门管理 ListDepartments 返回管辖子树（含已停用子部门 5，确保主管停用后仍可重新启用或删除）
	deptTree, err := uc.ListDepartments(rdCtx, nil)
	if err != nil || len(deptTree) != 1 || deptTree[0].ID != 2 || len(deptTree[0].Children) != 2 {
		t.Fatalf("expected RD visible dept tree 2->[4,5], got %+v err=%v", deptTree, err)
	}
	// 主管可以重新启用自己名下已停用的子部门 5
	if _, err := uc.UpdateDepartment(rdCtx, &Department{ID: 5, ParentID: 2, Name: "恢复项目组", Status: 1}); err != nil {
		t.Fatalf("expected rd_mgr re-enabling own disabled child dept(5) to succeed, got %v", err)
	}

	// 3. 部门写操作隔离 + 启停护栏
	if _, err := uc.CreateDepartment(rdCtx, &Department{ParentID: 0, Name: "越权顶级"}); err == nil {
		t.Fatalf("expected non-ALL creating root department to be denied")
	}
	if _, err := uc.CreateDepartment(rdCtx, &Department{ParentID: 3, Name: "运营子组"}); err == nil {
		t.Fatalf("expected rd_mgr creating dept under ops(3) to be denied")
	}
	if _, err := uc.CreateDepartment(rdCtx, &Department{ParentID: 5, Name: "停用下子组"}); err == nil {
		t.Fatalf("expected creating dept under disabled parent(5) to be denied")
	}
	if _, err := uc.UpdateDepartment(rdCtx, &Department{ID: 2, ParentID: 1, Name: "研发中心", Status: 0}); err == nil {
		t.Fatalf("expected disabling dept(2) with active child(4) to be blocked")
	}
	if err := uc.DeleteDepartment(rdCtx, 3); err == nil {
		t.Fatalf("expected rd_mgr deleting ops dept(3) to be denied")
	}
	if _, err := uc.CreateUser(rdCtx, &User{Username: "u_disabled_dept", DeptID: 5}, "Pass@123", nil); err == nil {
		t.Fatalf("expected assigning user to disabled dept(5) to be denied")
	}

	// 4. 防越权提权：禁止给自己配角色、禁止授予 ALL 角色、禁止授予跨部门 CUSTOM 角色
	if err := uc.AssignUserRoles(rdCtx, 2, []int64{4}); err == nil {
		t.Fatalf("expected non-super_admin self role assignment to be denied")
	}
	if err := uc.AssignUserRoles(rdCtx, 3, []int64{2}); err == nil {
		t.Fatalf("expected rd_mgr granting ALL-scope company_hr role to be denied")
	}
	if err := uc.AssignUserRoles(rdCtx, 3, []int64{3}); err == nil {
		t.Fatalf("expected rd_mgr granting cross-dept CUSTOM [2,3] role to be denied")
	}
	if err := uc.AssignUserRoles(rdCtx, 3, []int64{4}); err != nil {
		t.Fatalf("expected rd_mgr granting normal rd_dev role to subordinate to succeed, got %v", err)
	}

	// 5. 审计日志 DataScope 隔离：研发主管仅看到研发成员日志(ID=102)，看不到 admin(101) 与 ops(103)
	logs, total, err := uc.ListOperationLogs(rdCtx, &ListOperationLogsParams{Page: 1, PageSize: 20})
	if err != nil || total != 1 || len(logs) != 1 || logs[0].ID != 102 {
		t.Fatalf("expected only RD op log 102, got total=%d logs=%+v err=%v", total, logs, err)
	}
}

func TestSecurityAuditRegressionFixes(t *testing.T) {
	hashed, _ := bcrypt.GenerateFromPassword([]byte("Secret@123"), bcrypt.MinCost)
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "admin", PasswordHash: string(hashed), DeptID: 1, Roles: []string{SuperAdminRoleCode}, Status: 1},
			2: {ID: 2, Username: "rd_dept_only", DeptID: 2, Roles: []string{"rd_dept"}, Status: 1},
			3: {ID: 3, Username: "rd_peer", DeptID: 2, Roles: []string{"rd_emp"}, Status: 1},
			4: {ID: 4, Username: "self_user", DeptID: 2, Roles: []string{"self_role"}, Status: 1},
		},
		roles: map[int64]*Role{
			1: {ID: 1, Code: SuperAdminRoleCode, DataScope: DataScopeAll, Status: 1},
			2: {ID: 2, Code: "rd_dept_child", DataScope: DataScopeDeptAndChild, Status: 1},
			3: {ID: 3, Code: "rd_dept", DataScope: DataScopeDept, Status: 1},
		},
		depts: map[int64]*Department{
			1: {ID: 1, ParentID: 0, Name: "总部", Status: 1},
			2: {ID: 2, ParentID: 1, Name: "研发中心", Status: 1},
			4: {ID: 4, ParentID: 2, Name: "后端组", Status: 1},
		},
	}
	authConf := &conf.Auth{
		JwtSecret:            "test-secret-0123456789abcdef0123456789",
		AccessTtl:            durationpb.New(time.Hour),
		RefreshTtl:           durationpb.New(24 * time.Hour),
		LoginMaxFailures:     2,
		LoginLockDuration:    durationpb.New(5 * time.Minute),
		CaptchaEnabled:       false,
	}
	uc := NewIamUseCase(repo, authConf, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// 1. 大小写变体不能绕过登录失败锁定
	_, _, _ = uc.Login(context.Background(), "admin", "wrong1", "", "")
	_, _, err := uc.Login(context.Background(), "Admin", "wrong2", "", "")
	if err == nil || kerrors.Code(err) != 429 {
		t.Fatalf("expected 429 ACCOUNT_LOCKED across case variants, got %v", err)
	}
	if _, _, err := uc.Login(context.Background(), "ADMIN", "Secret@123", "", ""); err == nil || kerrors.Code(err) != 429 {
		t.Fatalf("expected locked account to block ADMIN login, got %v", err)
	}

	// 2. 非法 status=2 不可绕过 super_admin 保护或部门/菜单状态校验
	adminCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 1, Username: "admin", Roles: []string{SuperAdminRoleCode}, DataScope: DataScopeAll,
	})
	if _, err := uc.UpdateRole(adminCtx, &Role{ID: 1, Name: "超管", Status: 2}); err == nil {
		t.Fatalf("expected UpdateRole with status=2 on super_admin to be rejected")
	}
	if _, err := uc.UpdateDepartment(adminCtx, &Department{ID: 2, ParentID: 1, Name: "研发中心", Status: 2}); err == nil {
		t.Fatalf("expected UpdateDepartment with status=2 to be rejected")
	}
	if _, err := uc.UpdateMenu(adminCtx, &Menu{ID: 1, Type: MenuTypeDir, Title: "系统管理", Status: 2}); err == nil {
		t.Fatalf("expected UpdateMenu with status=2 to be rejected")
	}

	// 3. 仅拥有本部门 DEPT([2]) 的管理员不可授予展开后含子部门 [2,4] 的 DEPT_AND_CHILD 角色
	deptOnlyCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 2, Username: "rd_dept_only", Roles: []string{"rd_dept"}, DataScope: DataScopeCustom, ScopeIDs: []int64{2},
	})
	if err := uc.AssignUserRoles(deptOnlyCtx, 3, []int64{2}); err == nil {
		t.Fatalf("expected DEPT([2]) manager granting DEPT_AND_CHILD([2,4]) role to be denied")
	}
	// 非超管不可修改自己所属角色来放大数据权限
	if _, err := uc.UpdateRole(deptOnlyCtx, &Role{ID: 3, Name: "rd_dept", DataScope: DataScopeAll, Status: 1}); err == nil {
		t.Fatalf("expected non-super_admin escalating own role to ALL to be denied")
	}

	// 4. SELF 用户更新自己资料且部门未变时不应被误拦
	selfCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 4, Username: "self_user", Roles: []string{"self_role"}, DataScope: DataScopeSelf,
	})
	if _, err := uc.UpdateUser(selfCtx, &User{ID: 4, Nickname: "新名字", DeptID: 2}); err != nil {
		t.Fatalf("expected SELF user updating self with unchanged DeptID to succeed, got %v", err)
	}

	// 5. UpdateUser 将已有 DEPT_AND_CHILD 角色的下属从叶子部门(4)移至父部门(2)时触发防提权拦截（若父部门存在未管辖子部门）
	repo.depts[5] = &Department{ID: 5, ParentID: 2, Name: "未管辖子部门", Status: 1}
	repo.users[6] = &User{ID: 6, Username: "leaf_user", DeptID: 4, RoleIDs: []int64{2}, Roles: []string{"rd_dept_child"}, Status: 1}
	custom24Ctx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 2, Username: "rd_dept_only", Roles: []string{"rd_dept"}, DataScope: DataScopeCustom, ScopeIDs: []int64{2, 4},
	})
	if _, err := uc.UpdateUser(custom24Ctx, &User{ID: 6, Nickname: "leaf", DeptID: 2}); err == nil {
		t.Fatalf("expected UpdateUser moving DEPT_AND_CHILD user into parent dept with unmanaged child(5) to be denied")
	}

	// 6. 非超管不可给自身角色配 API 或删除跨范围角色
	if err := uc.AssignRoleApis(deptOnlyCtx, 3, []int64{1}); err == nil {
		t.Fatalf("expected non-super_admin AssignRoleApis on own role to be denied")
	}
	if err := uc.DeleteRole(deptOnlyCtx, 3); err == nil {
		t.Fatalf("expected non-super_admin DeleteRole on own role to be denied")
	}
}

func TestThirdPassSecurityAuditFixes(t *testing.T) {
	repo := &mockIamRepo{
		users: map[int64]*User{
			1: {ID: 1, Username: "admin", DeptID: 1, RoleIDs: []int64{1}, Roles: []string{SuperAdminRoleCode}, Status: 1},
			2: {ID: 2, Username: "rd_dept_only", DeptID: 2, RoleIDs: []int64{3}, Roles: []string{"rd_dept"}, Status: 1},
			3: {ID: 3, Username: "company_hr_in_rd", DeptID: 2, RoleIDs: []int64{2}, Roles: []string{"company_hr"}, Status: 1},
			4: {ID: 4, Username: "self_user", DeptID: 2, RoleIDs: []int64{4}, Roles: []string{"self_role"}, Status: 1},
			5: {ID: 5, Username: "rd_sub", DeptID: 2, RoleIDs: []int64{4}, Roles: []string{"self_role"}, Status: 1},
			6: {ID: 6, Username: "hr_all_non_super", DeptID: 1, RoleIDs: []int64{2}, Roles: []string{"company_hr"}, Status: 1},
		},
		roles: map[int64]*Role{
			1: {ID: 1, Code: SuperAdminRoleCode, Name: "超管", DataScope: DataScopeAll, Status: 1},
			2: {ID: 2, Code: "company_hr", Name: "全公司HR", DataScope: DataScopeAll, Status: 1},
			3: {ID: 3, Code: "rd_dept", Name: "研发仅本部门", DataScope: DataScopeDept, Status: 1},
			4: {ID: 4, Code: "self_role", Name: "普通员工", DataScope: DataScopeSelf, Status: 1},
			5: {ID: 5, Code: "custom_ref", Name: "自定义引用角色", DataScope: DataScopeCustom, ScopeIDs: []int64{2, 6}, Status: 1},
			6: {ID: 6, Code: "high_api_self", Name: "高危接口角色", DataScope: DataScopeSelf, Status: 1},
			7: {ID: 7, Code: "dept_child_tpl", Name: "全局部门主管模板", DataScope: DataScopeDeptAndChild, Status: 1},
		},
		userRoles: map[int64][]*Role{
			2: {{ID: 3, Code: "rd_dept", DataScope: DataScopeDept, Status: 1}},
			6: {{ID: 2, Code: "company_hr", DataScope: DataScopeAll, Status: 1}},
		},
		roleOps: map[int64][]string{
			2: {bffv1.OperationAuthServiceListUsers, bffv1.OperationAuthServiceAssignRoleApis},
			3: {bffv1.OperationAuthServiceListUsers, bffv1.OperationAuthServiceAssignRoleApis},
			4: {bffv1.OperationAuthServiceListUsers},
			6: {bffv1.OperationAuthServiceDeleteUser},
		},
		roleMenus: map[int64][]*Menu{
			3: {{ID: 10, Title: "用户管理", Status: 1}},
		},
		apis: []*Api{
			{ID: 1, Operation: bffv1.OperationAuthServiceListUsers},
			{ID: 2, Operation: bffv1.OperationAuthServiceDeleteUser},
		},
		depts: map[int64]*Department{
			1: {ID: 1, ParentID: 0, Name: "总部", Status: 1},
			2: {ID: 2, ParentID: 1, Name: "研发中心", Status: 1},
			4: {ID: 4, ParentID: 2, Name: "启用中未授权子部门", Status: 1},
			5: {ID: 5, ParentID: 2, Name: "已停用子部门", Status: 0},
			6: {ID: 6, ParentID: 1, Name: "被角色引用的叶子部门", Status: 1},
		},
	}
	uc := NewIamUseCase(repo, nil, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	deptOnlyCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 2, Username: "rd_dept_only", Roles: []string{"rd_dept"}, DeptID: 2, DataScope: DataScopeCustom, ScopeIDs: []int64{2},
	})
	selfCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 4, Username: "self_user", Roles: []string{"self_role"}, DeptID: 2, DataScope: DataScopeSelf,
	})
	hrAllCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 6, Username: "hr_all_non_super", Roles: []string{"company_hr"}, DeptID: 1, DataScope: DataScopeAll,
	})
	adminCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID: 1, Username: "admin", Roles: []string{SuperAdminRoleCode}, DeptID: 1, DataScope: DataScopeAll,
	})

	// 1. resolveManagedDeptSet 不应泄漏未授权的启用中子部门(4)，仅允许看到已停用子部门(5)
	tree, err := uc.ListDepartments(deptOnlyCtx, nil)
	if err != nil || len(tree) != 1 || tree[0].ID != 2 || len(tree[0].Children) != 1 || tree[0].Children[0].ID != 5 {
		t.Fatalf("expected deptOnlyCtx to see only dept 2 -> [disabled 5], got %+v err=%v", tree, err)
	}
	if _, err := uc.UpdateDepartment(deptOnlyCtx, &Department{ID: 4, ParentID: 2, Name: "越权修改", Status: 1}); err == nil {
		t.Fatalf("expected UpdateDepartment on active unmanaged child dept(4) to be denied")
	}
	// DataScopeSelf 不可修改或删除自身部门
	if _, err := uc.UpdateDepartment(selfCtx, &Department{ID: 2, ParentID: 1, Name: "篡改", Status: 1}); err == nil {
		t.Fatalf("expected DataScopeSelf UpdateDepartment to be denied")
	}
	if err := uc.DeleteDepartment(selfCtx, 2); err == nil {
		t.Fatalf("expected DataScopeSelf DeleteDepartment to be denied")
	}

	// 2. 部门主管不可通过重置密码/删除接管同部门内持有 ALL 权限的用户(ID=3)
	if err := uc.ResetPassword(deptOnlyCtx, 3, "Hack@123"); err == nil {
		t.Fatalf("expected ResetPassword on higher-privilege user in same dept to be denied")
	}
	if err := uc.DeleteUser(deptOnlyCtx, 3); err == nil {
		t.Fatalf("expected DeleteUser on higher-privilege user in same dept to be denied")
	}

	// 3. 非全局管理员不可创建/修改/删除动态 DEPT / DEPT_AND_CHILD 角色模板
	if _, err := uc.CreateRole(deptOnlyCtx, &Role{Code: "evil_tpl", Name: "越权模板", DataScope: DataScopeDeptAndChild}); err == nil {
		t.Fatalf("expected non-global CreateRole with DEPT_AND_CHILD to be denied")
	}
	if _, err := uc.UpdateRole(deptOnlyCtx, &Role{ID: 7, Name: "劫持模板", DataScope: DataScopeDeptAndChild, Status: 1}); err == nil {
		t.Fatalf("expected non-global UpdateRole on global DEPT_AND_CHILD role to be denied")
	}

	// 4. 非超管（含 DataScope=ALL 非超管）不可分配超出自身权限的 API、菜单或高危接口角色
	if err := uc.AssignRoleApis(deptOnlyCtx, 4, []int64{2}); err == nil {
		t.Fatalf("expected AssignRoleApis with unowned DeleteUser API to be denied")
	}
	if err := uc.AssignRoleApis(deptOnlyCtx, 4, []int64{1}); err != nil {
		t.Fatalf("expected AssignRoleApis with owned ListUsers API to succeed, got %v", err)
	}
	if err := uc.AssignRoleMenus(deptOnlyCtx, 4, []int64{99}); err == nil {
		t.Fatalf("expected AssignRoleMenus with unowned menu ID to be denied")
	}
	if err := uc.AssignRoleMenus(deptOnlyCtx, 4, []int64{10}); err != nil {
		t.Fatalf("expected AssignRoleMenus with owned menu ID to succeed, got %v", err)
	}
	if err := uc.AssignUserRoles(hrAllCtx, 5, []int64{6}); err == nil {
		t.Fatalf("expected non-super_admin ALL operator granting role with unowned DeleteUser API to be denied")
	}
	if err := uc.DeleteRole(deptOnlyCtx, 6); err == nil {
		t.Fatalf("expected non-super_admin deleting role holding unowned APIs to be denied")
	}

	// 5. 被 CUSTOM 角色引用的部门不可直接删除；负数 DeptID 必须拒绝
	if err := uc.DeleteDepartment(adminCtx, 6); err == nil {
		t.Fatalf("expected DeleteDepartment referenced by CUSTOM role scope_ids to be blocked")
	}
	if _, err := uc.CreateUser(adminCtx, &User{Username: "negdept", DeptID: -1}, "Pass@123", nil); err == nil {
		t.Fatalf("expected CreateUser with negative DeptID to be rejected")
	}
	if _, err := uc.UpdateUser(adminCtx, &User{ID: 5, Nickname: "neg", DeptID: -5}); err == nil {
		t.Fatalf("expected UpdateUser with negative DeptID to be rejected")
	}
}
