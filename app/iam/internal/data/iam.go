package data

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strconv"
	"time"

	"kratosv3-monorepo/app/iam/internal/biz"
	"kratosv3-monorepo/app/iam/internal/data/ent"
	entapi "kratosv3-monorepo/app/iam/internal/data/ent/api"
	entdept "kratosv3-monorepo/app/iam/internal/data/ent/department"
	entmenu "kratosv3-monorepo/app/iam/internal/data/ent/menu"
	entoplog "kratosv3-monorepo/app/iam/internal/data/ent/operationlog"
	entrole "kratosv3-monorepo/app/iam/internal/data/ent/role"
	entuser "kratosv3-monorepo/app/iam/internal/data/ent/user"
)

type iamRepo struct {
	data *Data
	log  *slog.Logger
}

func NewIamRepo(d *Data, logger *slog.Logger) biz.IamRepo {
	return &iamRepo{data: d, log: logger}
}

// === Redis Cache Keys ===
func keyTokenVer(uid int64) string      { return fmt.Sprintf("iam:user:ver:%d", uid) }
func keyUserRoles(uid int64) string     { return fmt.Sprintf("iam:user:roles:%d", uid) }
func keyRoleOps(roleID int64) string    { return fmt.Sprintf("iam:role:ops:%d", roleID) }
func keyLoginFail(username string) string { return fmt.Sprintf("iam:login:fail:%s", username) }
func keyLoginLock(username string) string { return fmt.Sprintf("iam:login:lock:%s", username) }

// === 1. 用户 CRUD ===

func (r *iamRepo) CreateUser(ctx context.Context, u *biz.User, roleIDs []int64) (*biz.User, error) {
	builder := r.data.db.User.Create().
		SetUsername(u.Username).
		SetPasswordHash(u.PasswordHash).
		SetNickname(u.Nickname).
		SetAvatar(u.Avatar).
		SetPhone(u.Phone).
		SetEmail(u.Email).
		SetStatus(u.Status).
		SetTokenVersion(1).
		SetDeptID(u.DeptID).
		SetRemark(u.Remark)
	if len(roleIDs) > 0 {
		builder.AddRoleIDs(roleIDs...).SetDefaultRoleID(roleIDs[0])
	}
	created, err := builder.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, biz.ErrUserAlreadyExists
		}
		return nil, err
	}
	return r.FindUserByID(ctx, created.ID)
}

func (r *iamRepo) UpdateUser(ctx context.Context, u *biz.User) (*biz.User, error) {
	exists, err := r.data.db.User.Query().
		Where(entuser.IDEQ(u.ID), entuser.DeletedAtIsNil()).
		Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, biz.ErrUserNotFound
	}
	if _, err := r.data.db.User.UpdateOneID(u.ID).
		SetNickname(u.Nickname).
		SetAvatar(u.Avatar).
		SetPhone(u.Phone).
		SetEmail(u.Email).
		SetDeptID(u.DeptID).
		SetRemark(u.Remark).
		Save(ctx); err != nil {
		return nil, err
	}
	return r.FindUserByID(ctx, u.ID)
}

func (r *iamRepo) UpdateUserProfile(ctx context.Context, u *biz.User) (*biz.User, error) {
	exists, err := r.data.db.User.Query().
		Where(entuser.IDEQ(u.ID), entuser.DeletedAtIsNil()).
		Exist(ctx)
	if err != nil {
		return nil, err
	}
	if !exists {
		return nil, biz.ErrUserNotFound
	}
	if _, err := r.data.db.User.UpdateOneID(u.ID).
		SetNickname(u.Nickname).
		SetAvatar(u.Avatar).
		SetPhone(u.Phone).
		SetEmail(u.Email).
		Save(ctx); err != nil {
		return nil, err
	}
	return r.FindUserByID(ctx, u.ID)
}

func (r *iamRepo) SoftDeleteUser(ctx context.Context, id int64) error {
	eu, err := r.data.db.User.Query().
		Where(entuser.IDEQ(id), entuser.DeletedAtIsNil()).
		Select(entuser.FieldID, entuser.FieldUsername).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrUserNotFound
		}
		return err
	}
	now := time.Now()
	// 软删除时自动给原用户名追加 __del_<timestamp> 后缀，释放原唯一索引，允许未来重建同名账号
	archivedName := formatDeletedUsername(eu.Username, now.Unix())
	affected, err := r.data.db.User.Update().
		Where(entuser.IDEQ(id), entuser.DeletedAtIsNil()).
		SetUsername(archivedName).
		SetDeletedAt(now).
		SetStatus(0).
		AddTokenVersion(1).
		Save(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return biz.ErrUserNotFound
	}
	r.evictUserCache(ctx, id)
	return nil
}

func formatDeletedUsername(username string, ts int64) string {
	suffix := fmt.Sprintf("__del_%d", ts)
	maxPrefix := 64 - len(suffix)
	if len(username) > maxPrefix {
		username = username[:maxPrefix]
	}
	return username + suffix
}

func (r *iamRepo) UpdateUserStatus(ctx context.Context, id int64, status int8) error {
	updater := r.data.db.User.Update().
		Where(entuser.IDEQ(id), entuser.DeletedAtIsNil()).
		SetStatus(status)
	// 禁用用户时递增 token_version，配合删 Redis 缓存实现“秒踢下线”
	if status == 0 {
		updater.AddTokenVersion(1)
	}
	affected, err := updater.Save(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return biz.ErrUserNotFound
	}
	r.evictUserCache(ctx, id)
	return nil
}

func (r *iamRepo) UpdateUserPassword(ctx context.Context, id int64, passwordHash string) error {
	affected, err := r.data.db.User.Update().
		Where(entuser.IDEQ(id), entuser.DeletedAtIsNil()).
		SetPasswordHash(passwordHash).
		AddTokenVersion(1). // 改密/重置密码后强制旧 Token 失效
		Save(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return biz.ErrUserNotFound
	}
	r.evictUserCache(ctx, id)
	return nil
}

func (r *iamRepo) UpdateUserDefaultRole(ctx context.Context, userID, roleID int64) (*biz.User, error) {
	affected, err := r.data.db.User.Update().
		Where(entuser.IDEQ(userID), entuser.DeletedAtIsNil()).
		SetDefaultRoleID(roleID).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	if affected == 0 {
		return nil, biz.ErrUserNotFound
	}
	return r.FindUserByID(ctx, userID)
}

func (r *iamRepo) FindUserByUsername(ctx context.Context, username string) (*biz.User, error) {
	eu, err := r.data.db.User.Query().
		Where(entuser.UsernameEQ(username), entuser.DeletedAtIsNil()).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}
	u := toBizUser(eu)
	r.enrichUserDeptNames(ctx, []*biz.User{u})
	return u, nil
}

func (r *iamRepo) FindUserByID(ctx context.Context, id int64) (*biz.User, error) {
	eu, err := r.data.db.User.Query().
		Where(entuser.IDEQ(id), entuser.DeletedAtIsNil()).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}
	u := toBizUser(eu)
	r.enrichUserDeptNames(ctx, []*biz.User{u})
	return u, nil
}

func (r *iamRepo) ListUsers(ctx context.Context, params *biz.ListUsersParams) ([]*biz.User, int64, error) {
	q := r.data.db.User.Query().Where(entuser.DeletedAtIsNil())
	if params != nil {
		if params.Keyword != "" {
			q = q.Where(entuser.Or(
				entuser.UsernameContains(params.Keyword),
				entuser.NicknameContains(params.Keyword),
				entuser.PhoneContains(params.Keyword),
			))
		}
		if params.Status != nil {
			q = q.Where(entuser.StatusEQ(*params.Status))
		}
		if params.DeptID != nil && *params.DeptID > 0 {
			// 按部门筛选时自动包含该部门及其所有子部门用户
			deptIDs := r.collectDeptAndDescendantIDs(ctx, *params.DeptID)
			q = q.Where(entuser.DeptIDIn(deptIDs...))
		}
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(params.Page, params.PageSize)
	rows, err := q.WithRoles().
		Order(ent.Desc(entuser.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	res := make([]*biz.User, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizUser(row))
	}
	r.enrichUserDeptNames(ctx, res)
	return res, int64(total), nil
}

func (r *iamRepo) enrichUserDeptNames(ctx context.Context, users []*biz.User) {
	idSet := make(map[int64]struct{})
	ids := make([]int64, 0)
	for _, u := range users {
		if u != nil && u.DeptID > 0 {
			if _, ok := idSet[u.DeptID]; !ok {
				idSet[u.DeptID] = struct{}{}
				ids = append(ids, u.DeptID)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	rows, err := r.data.db.Department.Query().
		Where(entdept.IDIn(ids...)).
		Select(entdept.FieldID, entdept.FieldName).
		All(ctx)
	if err != nil {
		return
	}
	nameMap := make(map[int64]string, len(rows))
	for _, d := range rows {
		nameMap[d.ID] = d.Name
	}
	for _, u := range users {
		if u != nil && u.DeptID > 0 {
			u.DeptName = nameMap[u.DeptID]
		}
	}
}

func (r *iamRepo) collectDeptAndDescendantIDs(ctx context.Context, rootID int64) []int64 {
	all, err := r.data.db.Department.Query().
		Select(entdept.FieldID, entdept.FieldParentID).
		All(ctx)
	if err != nil {
		return []int64{rootID}
	}
	childrenOf := make(map[int64][]int64, len(all))
	for _, d := range all {
		if d.ParentID > 0 && d.ParentID != d.ID {
			childrenOf[d.ParentID] = append(childrenOf[d.ParentID], d.ID)
		}
	}
	visited := map[int64]struct{}{rootID: {}}
	queue := []int64{rootID}
	res := []int64{rootID}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, cid := range childrenOf[cur] {
			if _, ok := visited[cid]; ok {
				continue
			}
			visited[cid] = struct{}{}
			res = append(res, cid)
			queue = append(queue, cid)
		}
	}
	return res
}

// === 2. Redis Cache-Aside 鉴权加速 ===

func (r *iamRepo) GetTokenVersion(ctx context.Context, userID int64) (int64, error) {
	val, err := r.data.rdb.Get(ctx, keyTokenVer(userID)).Result()
	if err == nil {
		if ver, parseErr := strconv.ParseInt(val, 10, 64); parseErr == nil {
			return ver, nil
		}
	}
	eu, err := r.data.db.User.Query().
		Where(entuser.IDEQ(userID), entuser.DeletedAtIsNil()).
		Select(entuser.FieldTokenVersion, entuser.FieldStatus).
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return -1, nil // 用户不存在或已软删，返回 -1 触发 TOKEN_REVOKED
		}
		return 0, err
	}
	if eu.Status != 1 {
		return -1, nil // 禁用用户返回 -1 触发秒踢
	}
	_ = r.data.rdb.Set(ctx, keyTokenVer(userID), eu.TokenVersion, r.data.cacheTTL).Err()
	return eu.TokenVersion, nil
}

func (r *iamRepo) BumpTokenVersion(ctx context.Context, userID int64) error {
	if err := r.data.db.User.Update().
		Where(entuser.IDEQ(userID), entuser.DeletedAtIsNil()).
		AddTokenVersion(1).
		Exec(ctx); err != nil {
		return err
	}
	r.evictUserCache(ctx, userID)
	return nil
}

func (r *iamRepo) GetUserRoles(ctx context.Context, userID int64) ([]*biz.Role, error) {
	if raw, err := r.data.rdb.Get(ctx, keyUserRoles(userID)).Bytes(); err == nil {
		var cached []*biz.Role
		if json.Unmarshal(raw, &cached) == nil {
			return cached, nil
		}
	}
	eu, err := r.data.db.User.Query().
		Where(entuser.IDEQ(userID), entuser.DeletedAtIsNil()).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}
	roles := make([]*biz.Role, 0, len(eu.Edges.Roles))
	for _, er := range eu.Edges.Roles {
		roles = append(roles, toBizRole(er))
	}
	if b, err := json.Marshal(roles); err == nil {
		_ = r.data.rdb.Set(ctx, keyUserRoles(userID), b, r.data.cacheTTL).Err()
	}
	return roles, nil
}

func (r *iamRepo) GetRoleOperations(ctx context.Context, roleID int64) ([]string, error) {
	key := keyRoleOps(roleID)
	members, err := r.data.rdb.SMembers(ctx, key).Result()
	if err == nil && len(members) > 0 {
		if len(members) == 1 && members[0] == "__EMPTY__" {
			return nil, nil
		}
		return members, nil
	}
	apis, err := r.data.db.Role.Query().
		Where(entrole.IDEQ(roleID)).
		QueryApis().
		Select(entapi.FieldOperation).
		All(ctx)
	if err != nil {
		return nil, err
	}
	ops := make([]string, 0, len(apis))
	for _, a := range apis {
		ops = append(ops, a.Operation)
	}
	pipe := r.data.rdb.Pipeline()
	pipe.Del(ctx, key)
	if len(ops) == 0 {
		pipe.SAdd(ctx, key, "__EMPTY__")
	} else {
		args := make([]any, len(ops))
		for i, op := range ops {
			args[i] = op
		}
		pipe.SAdd(ctx, key, args...)
	}
	pipe.Expire(ctx, key, r.data.cacheTTL)
	_, _ = pipe.Exec(ctx)
	return ops, nil
}

func (r *iamRepo) IsLoginLocked(ctx context.Context, username string) (bool, time.Duration, error) {
	ttl, err := r.data.rdb.TTL(ctx, keyLoginLock(username)).Result()
	if err != nil {
		return false, 0, err
	}
	if ttl > 0 {
		return true, ttl, nil
	}
	return false, 0, nil
}

func (r *iamRepo) RecordLoginFailure(ctx context.Context, username string, maxFailures int, lockDuration time.Duration) (bool, error) {
	failKey := keyLoginFail(username)
	count, err := r.data.rdb.Incr(ctx, failKey).Result()
	if err != nil {
		return false, err
	}
	if count == 1 {
		_ = r.data.rdb.Expire(ctx, failKey, lockDuration).Err()
	}
	if int(count) >= maxFailures {
		pipe := r.data.rdb.Pipeline()
		pipe.Set(ctx, keyLoginLock(username), "1", lockDuration)
		pipe.Del(ctx, failKey)
		if _, err := pipe.Exec(ctx); err != nil {
			return true, err
		}
		return true, nil
	}
	return false, nil
}

func (r *iamRepo) ClearLoginFailures(ctx context.Context, username string) error {
	return r.data.rdb.Del(ctx, keyLoginFail(username), keyLoginLock(username)).Err()
}

// === 3. 角色管理 ===

func (r *iamRepo) FindRoleByID(ctx context.Context, id int64) (*biz.Role, error) {
	er, err := r.data.db.Role.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrRoleNotFound
		}
		return nil, err
	}
	return toBizRole(er), nil
}

func (r *iamRepo) CountRoleChildren(ctx context.Context, roleID int64) (int, error) {
	return r.data.db.Role.Query().Where(entrole.ParentIDEQ(roleID)).Count(ctx)
}

func (r *iamRepo) CountRoleUsers(ctx context.Context, roleID int64) (int, error) {
	return r.data.db.User.Query().
		Where(
			entuser.DeletedAtIsNil(),
			entuser.HasRolesWith(entrole.IDEQ(roleID)),
		).
		Count(ctx)
}

func (r *iamRepo) CountActiveUsersByRoleCode(ctx context.Context, roleCode string) (int, error) {
	return r.data.db.User.Query().
		Where(
			entuser.DeletedAtIsNil(),
			entuser.StatusEQ(1),
			entuser.HasRolesWith(entrole.CodeEQ(roleCode)),
		).
		Count(ctx)
}

func (r *iamRepo) ListRoles(ctx context.Context, params *biz.ListRolesParams) ([]*biz.Role, error) {
	q := r.data.db.Role.Query()
	if params != nil {
		if params.Keyword != "" {
			q = q.Where(entrole.Or(
				entrole.CodeContains(params.Keyword),
				entrole.NameContains(params.Keyword),
			))
		}
		if params.Status != nil {
			q = q.Where(entrole.StatusEQ(*params.Status))
		}
	}
	rows, err := q.Order(ent.Asc(entrole.FieldSort), ent.Asc(entrole.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]*biz.Role, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizRole(row))
	}
	return res, nil
}

func (r *iamRepo) CreateRole(ctx context.Context, role *biz.Role) (*biz.Role, error) {
	builder := r.data.db.Role.Create().
		SetParentID(role.ParentID).
		SetCode(role.Code).
		SetName(role.Name).
		SetDefaultRouter(role.DefaultRouter).
		SetDataScope(role.DataScope).
		SetSort(role.Sort).
		SetStatus(role.Status).
		SetRemark(role.Remark)
	if len(role.ScopeIDs) > 0 {
		builder.SetScopeIds(role.ScopeIDs)
	}
	created, err := builder.Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, biz.ErrRoleAlreadyExists
		}
		return nil, err
	}
	return toBizRole(created), nil
}

func (r *iamRepo) UpdateRole(ctx context.Context, role *biz.Role) (*biz.Role, error) {
	updater := r.data.db.Role.UpdateOneID(role.ID).
		SetParentID(role.ParentID).
		SetName(role.Name).
		SetDefaultRouter(role.DefaultRouter).
		SetDataScope(role.DataScope).
		SetScopeIds(role.ScopeIDs).
		SetSort(role.Sort).
		SetStatus(role.Status).
		SetRemark(role.Remark)
	updated, err := updater.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrRoleNotFound
		}
		return nil, err
	}
	// 角色信息/状态/数据权限变更后，清理所有关联用户的角色缓存
	r.evictRoleUsersCache(ctx, role.ID)
	return toBizRole(updated), nil
}

func (r *iamRepo) DeleteRole(ctx context.Context, id int64) error {
	r.evictRoleUsersCache(ctx, id)
	if err := r.data.db.Role.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrRoleNotFound
		}
		return err
	}
	_ = r.data.rdb.Del(ctx, keyRoleOps(id)).Err()
	return nil
}

func (r *iamRepo) GetRoleMenuIDs(ctx context.Context, roleID int64) ([]int64, error) {
	ids, err := r.data.db.Role.Query().
		Where(entrole.IDEQ(roleID)).
		QueryMenus().
		IDs(ctx)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *iamRepo) AssignRoleMenus(ctx context.Context, roleID int64, menuIDs []int64) error {
	if err := r.data.db.Role.UpdateOneID(roleID).
		ClearMenus().
		AddMenuIDs(menuIDs...).
		Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrRoleNotFound
		}
		return err
	}
	return nil
}

func (r *iamRepo) GetRoleApiIDs(ctx context.Context, roleID int64) ([]int64, error) {
	ids, err := r.data.db.Role.Query().
		Where(entrole.IDEQ(roleID)).
		QueryApis().
		IDs(ctx)
	if err != nil {
		return nil, err
	}
	return ids, nil
}

func (r *iamRepo) AssignRoleApis(ctx context.Context, roleID int64, apiIDs []int64) error {
	if err := r.data.db.Role.UpdateOneID(roleID).
		ClearApis().
		AddAPIIDs(apiIDs...).
		Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrRoleNotFound
		}
		return err
	}
	// 删掉该角色的 Redis API 权限缓存，下一次鉴权立刻生效
	_ = r.data.rdb.Del(ctx, keyRoleOps(roleID)).Err()
	return nil
}

func (r *iamRepo) AssignUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	updater := r.data.db.User.UpdateOneID(userID).
		ClearRoles().
		AddRoleIDs(roleIDs...)
	if len(roleIDs) > 0 {
		updater.SetDefaultRoleID(roleIDs[0])
	} else {
		updater.SetDefaultRoleID(0)
	}
	if err := updater.Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrUserNotFound
		}
		return err
	}
	_ = r.data.rdb.Del(ctx, keyUserRoles(userID)).Err()
	return nil
}

// === 4. 菜单管理 ===

func (r *iamRepo) ListAllMenus(ctx context.Context, enabledOnly bool) ([]*biz.Menu, error) {
	q := r.data.db.Menu.Query()
	if enabledOnly {
		q = q.Where(entmenu.StatusEQ(1))
	}
	rows, err := q.Order(ent.Asc(entmenu.FieldSort), ent.Asc(entmenu.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]*biz.Menu, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizMenu(row))
	}
	return res, nil
}

func (r *iamRepo) ListMenusByRoleIDs(ctx context.Context, roleIDs []int64) ([]*biz.Menu, error) {
	if len(roleIDs) == 0 {
		return nil, nil
	}
	rows, err := r.data.db.Menu.Query().
		Where(
			entmenu.StatusEQ(1),
			entmenu.HasRolesWith(entrole.IDIn(roleIDs...)),
		).
		Order(ent.Asc(entmenu.FieldSort), ent.Asc(entmenu.FieldID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]*biz.Menu, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizMenu(row))
	}
	return res, nil
}

func (r *iamRepo) CountMenuChildren(ctx context.Context, menuID int64) (int, error) {
	return r.data.db.Menu.Query().Where(entmenu.ParentIDEQ(menuID)).Count(ctx)
}

func (r *iamRepo) CreateMenu(ctx context.Context, m *biz.Menu) (*biz.Menu, error) {
	created, err := r.data.db.Menu.Create().
		SetParentID(m.ParentID).
		SetType(m.Type).
		SetName(m.Name).
		SetPath(m.Path).
		SetComponent(m.Component).
		SetRedirect(m.Redirect).
		SetTitle(m.Title).
		SetIcon(m.Icon).
		SetPermsCode(m.PermsCode).
		SetSort(m.Sort).
		SetHidden(m.Hidden).
		SetKeepAlive(m.KeepAlive).
		SetStatus(m.Status).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return toBizMenu(created), nil
}

func (r *iamRepo) UpdateMenu(ctx context.Context, m *biz.Menu) (*biz.Menu, error) {
	updated, err := r.data.db.Menu.UpdateOneID(m.ID).
		SetParentID(m.ParentID).
		SetType(m.Type).
		SetName(m.Name).
		SetPath(m.Path).
		SetComponent(m.Component).
		SetRedirect(m.Redirect).
		SetTitle(m.Title).
		SetIcon(m.Icon).
		SetPermsCode(m.PermsCode).
		SetSort(m.Sort).
		SetHidden(m.Hidden).
		SetKeepAlive(m.KeepAlive).
		SetStatus(m.Status).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrMenuNotFound
		}
		return nil, err
	}
	return toBizMenu(updated), nil
}

func (r *iamRepo) DeleteMenu(ctx context.Context, id int64) error {
	if err := r.data.db.Menu.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrMenuNotFound
		}
		return err
	}
	return nil
}

// === 5. API 资源管理 ===

func (r *iamRepo) ListApis(ctx context.Context, params *biz.ListApisParams) ([]*biz.Api, int64, error) {
	q := r.data.db.Api.Query()
	if params != nil {
		if params.Group != "" {
			q = q.Where(entapi.GroupEQ(params.Group))
		}
		if params.Keyword != "" {
			q = q.Where(entapi.Or(
				entapi.OperationContains(params.Keyword),
				entapi.PathContains(params.Keyword),
				entapi.DescriptionContains(params.Keyword),
			))
		}
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(params.Page, params.PageSize)
	rows, err := q.Order(ent.Asc(entapi.FieldGroup), ent.Asc(entapi.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	res := make([]*biz.Api, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizApi(row))
	}
	return res, int64(total), nil
}

func (r *iamRepo) CreateApi(ctx context.Context, a *biz.Api) (*biz.Api, error) {
	created, err := r.data.db.Api.Create().
		SetGroup(a.Group).
		SetOperation(a.Operation).
		SetMethod(a.Method).
		SetPath(a.Path).
		SetDescription(a.Description).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, biz.ErrApiAlreadyExists
		}
		return nil, err
	}
	return toBizApi(created), nil
}

func (r *iamRepo) UpdateApi(ctx context.Context, a *biz.Api) (*biz.Api, error) {
	updated, err := r.data.db.Api.UpdateOneID(a.ID).
		SetGroup(a.Group).
		SetMethod(a.Method).
		SetPath(a.Path).
		SetDescription(a.Description).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrApiNotFound
		}
		return nil, err
	}
	return toBizApi(updated), nil
}

func (r *iamRepo) DeleteApi(ctx context.Context, id int64) error {
	// 查出关联该 API 的角色，删除后同步清理角色权限缓存
	roleIDs, _ := r.data.db.Api.Query().Where(entapi.IDEQ(id)).QueryRoles().IDs(ctx)
	if err := r.data.db.Api.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrApiNotFound
		}
		return err
	}
	for _, rid := range roleIDs {
		_ = r.data.rdb.Del(ctx, keyRoleOps(rid)).Err()
	}
	return nil
}

// === 6. 操作审计日志 ===

func (r *iamRepo) CreateOperationLog(ctx context.Context, l *biz.OperationLog) error {
	errMsg := l.ErrorMessage
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}
	return r.data.db.OperationLog.Create().
		SetOperatorID(l.OperatorID).
		SetUsername(l.Username).
		SetOperation(l.Operation).
		SetMethod(l.Method).
		SetPath(l.Path).
		SetClientIP(l.ClientIP).
		SetStatusCode(l.StatusCode).
		SetLatencyMs(l.LatencyMs).
		SetErrorMessage(errMsg).
		SetTraceID(l.TraceID).
		Exec(ctx)
}

func (r *iamRepo) ListOperationLogs(ctx context.Context, params *biz.ListOperationLogsParams) ([]*biz.OperationLog, int64, error) {
	q := r.data.db.OperationLog.Query()
	if params != nil {
		if params.Username != "" {
			q = q.Where(entoplog.UsernameContains(params.Username))
		}
		if params.Operation != "" {
			q = q.Where(entoplog.OperationContains(params.Operation))
		}
		if params.TraceID != "" {
			q = q.Where(entoplog.TraceIDEQ(params.TraceID))
		}
		if params.StatusCode != nil {
			q = q.Where(entoplog.StatusCodeEQ(*params.StatusCode))
		}
	}
	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}
	page, pageSize := normalizePage(params.Page, params.PageSize)
	rows, err := q.Order(ent.Desc(entoplog.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}
	res := make([]*biz.OperationLog, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizOperationLog(row))
	}
	return res, int64(total), nil
}

// === 缓存淘汰与模型转换辅助 ===

func (r *iamRepo) evictUserCache(ctx context.Context, userID int64) {
	_ = r.data.rdb.Del(ctx, keyTokenVer(userID), keyUserRoles(userID)).Err()
}

func (r *iamRepo) evictRoleUsersCache(ctx context.Context, roleID int64) {
	userIDs, err := r.data.db.Role.Query().Where(entrole.IDEQ(roleID)).QueryUsers().IDs(ctx)
	if err != nil || len(userIDs) == 0 {
		return
	}
	keys := make([]string, 0, len(userIDs))
	for _, uid := range userIDs {
		keys = append(keys, keyUserRoles(uid))
	}
	_ = r.data.rdb.Del(ctx, keys...).Err()
}

func normalizePage(page, pageSize int) (int, int) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	return page, pageSize
}

func toBizUser(eu *ent.User) *biz.User {
	u := &biz.User{
		ID:            eu.ID,
		Username:      eu.Username,
		PasswordHash:  eu.PasswordHash,
		Nickname:      eu.Nickname,
		Avatar:        eu.Avatar,
		Phone:         eu.Phone,
		Email:         eu.Email,
		Status:        eu.Status,
		TokenVersion:  eu.TokenVersion,
		DefaultRoleID: eu.DefaultRoleID,
		DeptID:        eu.DeptID,
		Remark:        eu.Remark,
		CreatedAt:     eu.CreatedAt,
	}
	for _, r := range eu.Edges.Roles {
		u.RoleIDs = append(u.RoleIDs, r.ID)
		u.Roles = append(u.Roles, r.Code)
	}
	return u
}

func toBizRole(er *ent.Role) *biz.Role {
	return &biz.Role{
		ID:            er.ID,
		ParentID:      er.ParentID,
		Code:          er.Code,
		Name:          er.Name,
		DefaultRouter: er.DefaultRouter,
		DataScope:     er.DataScope,
		ScopeIDs:      er.ScopeIds,
		Sort:          er.Sort,
		Status:        er.Status,
		Remark:        er.Remark,
	}
}

func toBizMenu(em *ent.Menu) *biz.Menu {
	return &biz.Menu{
		ID:        em.ID,
		ParentID:  em.ParentID,
		Type:      em.Type,
		Name:      em.Name,
		Path:      em.Path,
		Component: em.Component,
		Redirect:  em.Redirect,
		Title:     em.Title,
		Icon:      em.Icon,
		PermsCode: em.PermsCode,
		Sort:      em.Sort,
		Hidden:    em.Hidden,
		KeepAlive: em.KeepAlive,
		Status:    em.Status,
	}
}

func toBizApi(ea *ent.Api) *biz.Api {
	return &biz.Api{
		ID:          ea.ID,
		Group:       ea.Group,
		Operation:   ea.Operation,
		Method:      ea.Method,
		Path:        ea.Path,
		Description: ea.Description,
	}
}

func toBizOperationLog(el *ent.OperationLog) *biz.OperationLog {
	return &biz.OperationLog{
		ID:           el.ID,
		OperatorID:   el.OperatorID,
		Username:     el.Username,
		Operation:    el.Operation,
		Method:       el.Method,
		Path:         el.Path,
		ClientIP:     el.ClientIP,
		StatusCode:   el.StatusCode,
		LatencyMs:    el.LatencyMs,
		ErrorMessage: el.ErrorMessage,
		TraceID:      el.TraceID,
		CreatedAt:    el.CreatedAt,
	}
}

// === 7. 部门 / 组织管理 ===

func (r *iamRepo) FindDepartmentByID(ctx context.Context, id int64) (*biz.Department, error) {
	ed, err := r.data.db.Department.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return toBizDepartment(ed), nil
}

func (r *iamRepo) ListDepartments(ctx context.Context, params *biz.ListDepartmentsParams) ([]*biz.Department, error) {
	q := r.data.db.Department.Query()
	if params != nil {
		if params.Keyword != "" {
			q = q.Where(entdept.Or(
				entdept.NameContains(params.Keyword),
				entdept.CodeContains(params.Keyword),
			))
		}
		if params.Status != nil {
			q = q.Where(entdept.StatusEQ(*params.Status))
		}
	}
	rows, err := q.Order(ent.Asc(entdept.FieldSort), ent.Asc(entdept.FieldID)).All(ctx)
	if err != nil {
		return nil, err
	}
	res := make([]*biz.Department, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizDepartment(row))
	}
	return res, nil
}

func (r *iamRepo) CreateDepartment(ctx context.Context, d *biz.Department) (*biz.Department, error) {
	created, err := r.data.db.Department.Create().
		SetParentID(d.ParentID).
		SetName(d.Name).
		SetCode(d.Code).
		SetLeader(d.Leader).
		SetPhone(d.Phone).
		SetEmail(d.Email).
		SetSort(d.Sort).
		SetStatus(d.Status).
		SetRemark(d.Remark).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return toBizDepartment(created), nil
}

func (r *iamRepo) UpdateDepartment(ctx context.Context, d *biz.Department) (*biz.Department, error) {
	updated, err := r.data.db.Department.UpdateOneID(d.ID).
		SetParentID(d.ParentID).
		SetName(d.Name).
		SetCode(d.Code).
		SetLeader(d.Leader).
		SetPhone(d.Phone).
		SetEmail(d.Email).
		SetSort(d.Sort).
		SetStatus(d.Status).
		SetRemark(d.Remark).
		Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrDeptNotFound
		}
		return nil, err
	}
	return toBizDepartment(updated), nil
}

func (r *iamRepo) DeleteDepartment(ctx context.Context, id int64) error {
	if err := r.data.db.Department.DeleteOneID(id).Exec(ctx); err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrDeptNotFound
		}
		return err
	}
	return nil
}

func (r *iamRepo) CountDepartmentChildren(ctx context.Context, deptID int64) (int, error) {
	return r.data.db.Department.Query().Where(entdept.ParentIDEQ(deptID)).Count(ctx)
}

func (r *iamRepo) CountDepartmentUsers(ctx context.Context, deptID int64) (int, error) {
	return r.data.db.User.Query().
		Where(entuser.DeptIDEQ(deptID), entuser.DeletedAtIsNil()).
		Count(ctx)
}

func toBizDepartment(ed *ent.Department) *biz.Department {
	return &biz.Department{
		ID:       ed.ID,
		ParentID: ed.ParentID,
		Name:     ed.Name,
		Code:     ed.Code,
		Leader:   ed.Leader,
		Phone:    ed.Phone,
		Email:    ed.Email,
		Sort:     ed.Sort,
		Status:   ed.Status,
		Remark:   ed.Remark,
	}
}
