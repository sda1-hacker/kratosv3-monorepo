package auth

import (
	"context"
	"strconv"
	"strings"

	kmd "github.com/go-kratos/kratos/v3/metadata"
)

const (
	// Kratos 规范：以 x-md-global- 开头的 Metadata 会自动跨多跳 gRPC 透传！
	MDKeyUserID   = "x-md-global-user-id"
	MDKeyUsername = "x-md-global-username"
	MDKeyRoles    = "x-md-global-roles"
)

type operatorCtxKey struct{}

// Operator 当前发起请求的操作员身份（整个 Monorepo 通用！）
type Operator struct {
	UserID   int64
	Username string
	Roles    []string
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
	)
	return ctx
}

// OperatorFromContext 无论在 BFF 还是任意下游 gRPC 微服务里，都用这一行拿到当前操作员！
func OperatorFromContext(ctx context.Context) (*Operator, bool) {
	// 1. 优先从本进程 context 取（BFF 内部直接命中）
	if op, ok := ctx.Value(operatorCtxKey{}).(*Operator); ok && op != nil {
		return op, true
	}
	// 2. 从 Kratos Server Metadata 取（下游 gRPC 服务命中）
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
	var roles []string
	if r := md.Get(MDKeyRoles); r != "" {
		for _, item := range strings.Split(r, ",") {
			if item != "" {
				roles = append(roles, item)
			}
		}
	}
	return &Operator{
		UserID:   uid,
		Username: md.Get(MDKeyUsername),
		Roles:    roles,
	}, true
}
