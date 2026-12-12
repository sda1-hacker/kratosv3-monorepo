package data

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"kratosv3-monorepo/app/iam/internal/biz"
	"kratosv3-monorepo/app/iam/internal/data/ent"
	entrole "kratosv3-monorepo/app/iam/internal/data/ent/role"
	entuser "kratosv3-monorepo/app/iam/internal/data/ent/user"

	"github.com/redis/go-redis/v9"
)

const cacheTTL = 30 * time.Minute

func tokenVersionKey(uid int64) string { return fmt.Sprintf("iam:user:ver:%d", uid) }
func userRolesKey(uid int64) string    { return fmt.Sprintf("iam:user:roles:%d", uid) }
func roleOpsKey(rid int64) string      { return fmt.Sprintf("iam:role:ops:%d", rid) }

type iamRepo struct {
	data *Data
	log  *slog.Logger
}

func NewIamRepo(data *Data, logger *slog.Logger) biz.IamRepo {
	return &iamRepo{data: data, log: logger}
}

func (r *iamRepo) CreateUser(ctx context.Context, username, passwordHash string) (*biz.User, error) {
	po, err := r.data.db.User.Create().
		SetUsername(username).
		SetPasswordHash(passwordHash).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, biz.ErrUserAlreadyExists
		}
		return nil, err
	}
	return toBizUser(po), nil
}

func (r *iamRepo) FindUserByUsername(ctx context.Context, username string) (*biz.User, error) {
	po, err := r.data.db.User.Query().
		Where(entuser.UsernameEQ(username)).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}
	return toBizUser(po), nil
}

func (r *iamRepo) FindUserByID(ctx context.Context, id int64) (*biz.User, error) {
	po, err := r.data.db.User.Query().
		Where(entuser.IDEQ(id)).
		WithRoles().
		Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrUserNotFound
		}
		return nil, err
	}
	return toBizUser(po), nil
}

// GetTokenVersion Cache-Aside 读：先查 Redis，未命中再查 MySQL 并回填 Redis
func (r *iamRepo) GetTokenVersion(ctx context.Context, userID int64) (int64, error) {
	key := tokenVersionKey(userID)
	ver, err := r.data.rdb.Get(ctx, key).Int64()
	if err == nil {
		return ver, nil
	}
	if !errors.Is(err, redis.Nil) {
		r.log.WarnContext(ctx, "redis get token_version failed, fallback to mysql", slog.Any("err", err))
	}

	po, err := r.data.db.User.Get(ctx, userID)
	if err != nil {
		if ent.IsNotFound(err) {
			return 0, biz.ErrUserNotFound
		}
		return 0, err
	}
	_ = r.data.rdb.Set(ctx, key, po.TokenVersion, cacheTTL).Err()
	return po.TokenVersion, nil
}

// BumpTokenVersion Cache-Aside 写：先更新 MySQL 版本号 +1，再删 Redis 缓存（全集群秒踢）
func (r *iamRepo) BumpTokenVersion(ctx context.Context, userID int64) error {
	err := r.data.db.User.UpdateOneID(userID).AddTokenVersion(1).Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrUserNotFound
		}
		return err
	}
	_ = r.data.rdb.Del(ctx, tokenVersionKey(userID)).Err()
	return nil
}

// GetUserRoles Cache-Aside 读：缓存用户拥有的角色列表
func (r *iamRepo) GetUserRoles(ctx context.Context, userID int64) ([]*biz.Role, error) {
	key := userRolesKey(userID)
	if raw, err := r.data.rdb.Get(ctx, key).Bytes(); err == nil {
		var cached []*biz.Role
		if json.Unmarshal(raw, &cached) == nil {
			return cached, nil
		}
	}

	pos, err := r.data.db.User.Query().
		Where(entuser.IDEQ(userID)).
		QueryRoles().
		All(ctx)
	if err != nil {
		return nil, err
	}
	roles := make([]*biz.Role, 0, len(pos))
	for _, po := range pos {
		roles = append(roles, &biz.Role{ID: po.ID, Code: po.Code, Name: po.Name})
	}
	// 即使是空切片也写入缓存（"[]"），防止缓存穿透！
	if raw, err := json.Marshal(roles); err == nil {
		_ = r.data.rdb.Set(ctx, key, raw, cacheTTL).Err()
	}
	return roles, nil
}

// GetRoleOperations Cache-Aside 读：缓存角色拥有的 Kratos Operation 列表
func (r *iamRepo) GetRoleOperations(ctx context.Context, roleID int64) ([]string, error) {
	key := roleOpsKey(roleID)
	if raw, err := r.data.rdb.Get(ctx, key).Bytes(); err == nil {
		var cached []string
		if json.Unmarshal(raw, &cached) == nil {
			return cached, nil
		}
	}

	perms, err := r.data.db.Role.Query().
		Where(entrole.IDEQ(roleID)).
		QueryPermissions().
		All(ctx)
	if err != nil {
		return nil, err
	}
	ops := make([]string, 0, len(perms))
	for _, p := range perms {
		ops = append(ops, p.Operation)
	}
	if raw, err := json.Marshal(ops); err == nil {
		_ = r.data.rdb.Set(ctx, key, raw, cacheTTL).Err()
	}
	return ops, nil
}

func (r *iamRepo) CreateRole(ctx context.Context, code, name string) (*biz.Role, error) {
	po, err := r.data.db.Role.Create().SetCode(code).SetName(name).Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, biz.ErrRoleAlreadyExists
		}
		return nil, err
	}
	return &biz.Role{ID: po.ID, Code: po.Code, Name: po.Name}, nil
}

func (r *iamRepo) CreatePermission(ctx context.Context, code, name, operation string) (*biz.Permission, error) {
	po, err := r.data.db.Permission.Create().
		SetCode(code).
		SetName(name).
		SetOperation(operation).
		Save(ctx)
	if err != nil {
		if ent.IsConstraintError(err) {
			return nil, biz.ErrPermissionAlreadyExists
		}
		return nil, err
	}
	return &biz.Permission{ID: po.ID, Code: po.Code, Name: po.Name, Operation: po.Operation}, nil
}

// AssignRolePermissions 覆盖绑定角色权限，并清除该角色的 Redis 缓存
func (r *iamRepo) AssignRolePermissions(ctx context.Context, roleID int64, permIDs []int64) error {
	err := r.data.db.Role.UpdateOneID(roleID).
		ClearPermissions().
		AddPermissionIDs(permIDs...).
		Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrRoleNotFound
		}
		return err
	}
	_ = r.data.rdb.Del(ctx, roleOpsKey(roleID)).Err()
	return nil
}

// AssignUserRoles 覆盖绑定用户角色，并清除该用户的角色 Redis 缓存（权限立刻生效！）
func (r *iamRepo) AssignUserRoles(ctx context.Context, userID int64, roleIDs []int64) error {
	err := r.data.db.User.UpdateOneID(userID).
		ClearRoles().
		AddRoleIDs(roleIDs...).
		Exec(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return biz.ErrUserNotFound
		}
		return err
	}
	_ = r.data.rdb.Del(ctx, userRolesKey(userID)).Err()
	return nil
}

func toBizUser(po *ent.User) *biz.User {
	u := &biz.User{
		ID:           po.ID,
		Username:     po.Username,
		PasswordHash: po.PasswordHash,
		Status:       po.Status,
		TokenVersion: po.TokenVersion,
	}
	for _, role := range po.Edges.Roles {
		u.RoleIDs = append(u.RoleIDs, role.ID)
		u.Roles = append(u.Roles, role.Code)
	}
	return u
}
