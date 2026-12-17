package auth

import (
	"context"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"

	kmd "github.com/go-kratos/kratos/v3/metadata"
)

const (
	// Kratos 规范：以 x-md-global- 开头的 Metadata 会自动跨多跳 gRPC 透传！
	MDKeyUserID    = "x-md-global-user-id"
	MDKeyUsername  = "x-md-global-username"
	MDKeyRoles     = "x-md-global-roles"
	MDKeyDeptID    = "x-md-global-dept-id"
	MDKeyDataScope = "x-md-global-data-scope"
	MDKeyScopeIDs  = "x-md-global-scope-ids"
)

type operatorCtxKey struct{}
type operatorSlotCtxKey struct{}

// operatorSlot 允许入口外层中间件（如 AccessLog / AuditLog）在鉴权中间件运行之后，
// 依然能读到本次请求最终解析出的操作员身份，而无需改变外层 ctx 的不可变值语义。
type operatorSlot struct {
	op atomic.Pointer[Operator]
}

// WithOperatorSlot 在请求最外层挂载一个每请求独立的操作员槽位。
func WithOperatorSlot(ctx context.Context) context.Context {
	return context.WithValue(ctx, operatorSlotCtxKey{}, &operatorSlot{})
}

// RecordOperatorInSlot 将操作员身份写入当前请求槽位（供外层日志/审计中间件读取，不透传给下游 gRPC）。
func RecordOperatorInSlot(ctx context.Context, op *Operator) {
	if op == nil {
		return
	}
	if slot, ok := ctx.Value(operatorSlotCtxKey{}).(*operatorSlot); ok && slot != nil {
		slot.op.Store(op)
	}
}

// Operator 当前发起请求的操作员身份与通用数据权限上下文（通过 Kratos Global Metadata 跨服务透传）
type Operator struct {
	UserID    int64    // 操作员用户 ID
	Username  string   // 操作员登录用户名
	Roles     []string // 操作员所有启用角色编码列表
	DeptID    int64    // 操作员所属主部门 ID（下游业务创建记录时自动归属部门，确保上级主管可见）
	DataScope string   // 合并后的数据权限范围：ALL（全部）/ CUSTOM（指定范围 ID）/ SELF（仅本人）
	ScopeIDs  []int64  // 当 DataScope == "CUSTOM" 时允许访问的数据范围 ID 列表（如部门/租户/门店/仓库 ID）
}

// WithOperator 在 BFF 鉴权通过后调用：
// 1. 存入本进程 context（并同步写入外层 operatorSlot 供日志/审计中间件读取）
// 2. 写入 Kratos Client Metadata（给所有下游 gRPC 服务自动透传）
func WithOperator(ctx context.Context, op *Operator) context.Context {
	RecordOperatorInSlot(ctx, op)
	ctx = context.WithValue(ctx, operatorCtxKey{}, op)
	ctx = kmd.AppendToClientContext(ctx,
		MDKeyUserID, strconv.FormatInt(op.UserID, 10),
		MDKeyUsername, url.QueryEscape(op.Username),
		MDKeyRoles, joinEscapedStrings(op.Roles),
		MDKeyDeptID, strconv.FormatInt(op.DeptID, 10),
		MDKeyDataScope, op.DataScope,
		MDKeyScopeIDs, joinInt64s(op.ScopeIDs),
	)
	return ctx
}

// OperatorFromContext 无论在 BFF 还是任意下游 gRPC 微服务里，都用这一行拿到当前操作员！
func OperatorFromContext(ctx context.Context) (*Operator, bool) {
	if op, ok := ctx.Value(operatorCtxKey{}).(*Operator); ok && op != nil {
		return op, true
	}
	if slot, ok := ctx.Value(operatorSlotCtxKey{}).(*operatorSlot); ok && slot != nil {
		if op := slot.op.Load(); op != nil {
			return op, true
		}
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
	deptID, _ := strconv.ParseInt(md.Get(MDKeyDeptID), 10, 64)
	return &Operator{
		UserID:    uid,
		Username:  unescapeMetadataValue(md.Get(MDKeyUsername)),
		Roles:     splitEscapedStrings(md.Get(MDKeyRoles)),
		DeptID:    deptID,
		DataScope: md.Get(MDKeyDataScope),
		ScopeIDs:  splitInt64s(md.Get(MDKeyScopeIDs)),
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

func joinEscapedStrings(items []string) string {
	if len(items) == 0 {
		return ""
	}
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = url.QueryEscape(item)
	}
	return strings.Join(parts, ",")
}

func splitEscapedStrings(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(s, ",") {
		if item != "" {
			out = append(out, unescapeMetadataValue(item))
		}
	}
	return out
}

func unescapeMetadataValue(s string) string {
	if s == "" {
		return ""
	}
	if decoded, err := url.QueryUnescape(s); err == nil {
		return decoded
	}
	return s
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
