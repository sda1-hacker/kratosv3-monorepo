package auth

import (
	"context"
	"strconv"
	"strings"

	kmd "github.com/go-kratos/kratos/v3/metadata"
)

const (
	// Kratos 规范：以 x-md-global- 开头的 Metadata 会自动跨多跳 gRPC 透传！
	MDKeyUserID       = "x-md-global-user-id"
	MDKeyUsername     = "x-md-global-username"
	MDKeyRoles        = "x-md-global-roles"
	MDKeyDataScope    = "x-md-global-data-scope"
	MDKeyWarehouseIDs = "x-md-global-warehouse-ids"
)

type operatorCtxKey struct{}

// Operator 当前发起请求的操作员身份与 WMS 数据权限上下文（通过 Kratos Global Metadata 跨服务透传）
type Operator struct {
	UserID       int64    // 操作员用户 ID
	Username     string   // 操作员登录用户名
	Roles        []string // 操作员所有启用角色编码列表
	DataScope    string   // 合并后的 WMS 数据权限范围：ALL（全仓库）/ CUSTOM（指定仓库）/ SELF（仅本人）
	WarehouseIDs []int64  // 当 DataScope == "CUSTOM" 时允许访问的仓库 ID 列表
}

// WithOperator 在 BFF 鉴权通过后调用：
// 1. 存入本进程 context（给 BFF 自己用）
// 2. 写入 Kratos Client Metadata（给所有下游 gRPC 服务自动透传）
func WithOperator(ctx context.Context, op *Operator) context.Context {
	ctx = context.WithValue(ctx, operatorCtxKey{}, op)
	ctx = kmd.AppendToClientContext(ctx,
		MDKeyUserID, strconv.FormatInt(op.UserID, 10),
		MDKeyUsername, op.Username,
		MDKeyRoles, strings.Join(op.Roles, ","),
		MDKeyDataScope, op.DataScope,
		MDKeyWarehouseIDs, joinInt64s(op.WarehouseIDs),
	)
	return ctx
}

// OperatorFromContext 无论在 BFF 还是任意下游 gRPC 微服务里，都用这一行拿到当前操作员！
func OperatorFromContext(ctx context.Context) (*Operator, bool) {
	if op, ok := ctx.Value(operatorCtxKey{}).(*Operator); ok && op != nil {
		return op, true
	}
	md, ok := kmd.FromServerContext(ctx)
	if !ok {
		return nil, false
	}
	uidStr := md.Get(MDKeyUserID)
	if uidStr == "" {
		return nil, false
	}
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		return nil, false
	}
	return &Operator{
		UserID:       uid,
		Username:     md.Get(MDKeyUsername),
		Roles:        splitStrings(md.Get(MDKeyRoles)),
		DataScope:    md.Get(MDKeyDataScope),
		WarehouseIDs: splitInt64s(md.Get(MDKeyWarehouseIDs)),
	}, true
}

func joinInt64s(nums []int64) string {
	if len(nums) == 0 {
		return ""
	}
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.FormatInt(n, 10)
	}
	return strings.Join(parts, ",")
}

func splitStrings(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(s, ",") {
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func splitInt64s(s string) []int64 {
	if s == "" {
		return nil
	}
	var out []int64
	for _, item := range strings.Split(s, ",") {
		if item == "" {
			continue
		}
		if v, err := strconv.ParseInt(item, 10, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}
