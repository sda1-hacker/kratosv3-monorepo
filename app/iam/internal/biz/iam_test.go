package biz

import (
	"context"
	"log/slog"
	"os"
	"slices"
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
	roleChildren     map[int64]int
	roleUsers        map[int64]int
	activeRoleUsers  map[string]int
	menuChildren     map[int64]int
	depts            map[int64]*Department
	deptChildren     map[int64]int
	deptUsers        map[int64]int
	loginFailCounts  map[string]int
	loginLockedUntil map[string]time.Time
}

func (m *mockIamRepo) FindUserByUsername(_ context.Context, username string) (*User, error) {
	for _, u := range m.users {
		if u.Username == username {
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
func (m *mockIamRepo) UpdateRole(_ context.Context, r *Role) (*Role, error) { return r, nil }
func (m *mockIamRepo) DeleteRole(_ context.Context, _ int64) error          { return nil }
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
func (m *mockIamRepo) CountDepartmentUsers(_ context.Context, deptID int64) (int, error) {
	return m.deptUsers[deptID], nil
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

func TestMergeDataScope(t *testing.T) {
	scope, ids := mergeDataScope([]*Role{
		{ID: 1, Code: "op1", DataScope: DataScopeCustom, ScopeIDs: []int64{3, 1}, Status: 1},
		{ID: 2, Code: "op2", DataScope: DataScopeCustom, ScopeIDs: []int64{2, 3}, Status: 1},
		{ID: 3, Code: "disabled_all", DataScope: DataScopeAll, Status: 0},
	})
	if scope != DataScopeCustom || !slices.Equal(ids, []int64{1, 2, 3}) {
		t.Fatalf("expected CUSTOM [1 2 3], got %s %v", scope, ids)
	}

	scopeAll, idsAll := mergeDataScope([]*Role{
		{ID: 1, Code: "op1", DataScope: DataScopeCustom, ScopeIDs: []int64{1}, Status: 1},
		{ID: 2, Code: "mgr", DataScope: DataScopeAll, Status: 1},
	})
	if scopeAll != DataScopeAll || idsAll != nil {
		t.Fatalf("expected ALL nil, got %s %v", scopeAll, idsAll)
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
	otherAdminCtx := auth.WithOperator(context.Background(), &auth.Operator{UserID: 99, Username: "other"})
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
		if _, _, err := uc.Login(ctx, "alice", "wrong"); err == nil || kerrors.Code(err) != 401 {
			t.Fatalf("attempt %d expected 401, got %v", i+1, err)
		}
	}
	if _, _, err := uc.Login(ctx, "alice", "wrong"); err == nil || kerrors.Code(err) != 429 {
		t.Fatalf("3rd failed attempt expected 429 ACCOUNT_LOCKED, got %v", err)
	}
	// 锁定期间即使输入正确密码也应被拒（429）
	if _, _, err := uc.Login(ctx, "alice", "Correct@123"); err == nil || kerrors.Code(err) != 429 {
		t.Fatalf("login during lockout expected 429, got %v", err)
	}

	// 解除锁定后登录成功并清空失败计数
	_ = repo.ClearLoginFailures(ctx, "alice")
	pair, u, err := uc.Login(ctx, "alice", "Correct@123")
	if err != nil || pair.AccessToken == "" || u.Username != "alice" {
		t.Fatalf("expected successful login after unlock, got err=%v", err)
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
