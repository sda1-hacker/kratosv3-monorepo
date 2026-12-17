package auth

import (
	"context"
	"slices"
	"testing"
	"time"

	kmd "github.com/go-kratos/kratos/v3/metadata"
)

func TestOperatorContextAndMetadataRoundTrip(t *testing.T) {
	orig := &Operator{
		UserID:    42,
		Username:  "biz_admin",
		Roles:     []string{"dept_manager", "auditor"},
		DeptID:    10,
		DataScope: "CUSTOM",
		ScopeIDs:  []int64{10, 20, 30},
	}

	// 1. 同进程内读取
	ctx := WithOperator(context.Background(), orig)
	got, ok := OperatorFromContext(ctx)
	if !ok || got.UserID != orig.UserID || got.DataScope != "CUSTOM" || !slices.Equal(got.ScopeIDs, orig.ScopeIDs) {
		t.Fatalf("same-process round trip mismatch: got %+v", got)
	}

	// 2. 模拟跨 gRPC 服务（将 Client Metadata 复制到下游 Server Context）
	clientMD, ok := kmd.FromClientContext(ctx)
	if !ok {
		t.Fatalf("expected client metadata to be populated")
	}
	downstreamCtx := kmd.NewServerContext(context.Background(), clientMD)
	remoteOp, ok := OperatorFromContext(downstreamCtx)
	if !ok {
		t.Fatalf("expected operator extracted from downstream server metadata")
	}
	if remoteOp.UserID != 42 || remoteOp.Username != "biz_admin" ||
		remoteOp.DeptID != 10 ||
		!slices.Equal(remoteOp.Roles, []string{"dept_manager", "auditor"}) ||
		remoteOp.DataScope != "CUSTOM" ||
		!slices.Equal(remoteOp.ScopeIDs, []int64{10, 20, 30}) {
		t.Fatalf("downstream operator mismatch: got %+v", remoteOp)
	}

	// 3. 中文/非 ASCII 用户名与角色编码透传：原始 metadata 必须为合法可打印 ASCII，解码后精确还原
	cnOrig := &Operator{
		UserID:    88,
		Username:  "研发主管_张三",
		Roles:     []string{"部门主管", "role,with,comma"},
		DeptID:    2,
		DataScope: "CUSTOM",
		ScopeIDs:  []int64{2, 4},
	}
	cnCtx := WithOperator(context.Background(), cnOrig)
	cnMD, ok := kmd.FromClientContext(cnCtx)
	if !ok {
		t.Fatalf("expected client metadata for non-ASCII operator")
	}
	for _, key := range []string{MDKeyUsername, MDKeyRoles} {
		raw := cnMD.Get(key)
		for i := 0; i < len(raw); i++ {
			if raw[i] < 0x20 || raw[i] > 0x7e {
				t.Fatalf("metadata %s contains non-printable ASCII byte 0x%x in %q", key, raw[i], raw)
			}
		}
	}
	cnRemote, ok := OperatorFromContext(kmd.NewServerContext(context.Background(), cnMD))
	if !ok || cnRemote.Username != cnOrig.Username || !slices.Equal(cnRemote.Roles, cnOrig.Roles) {
		t.Fatalf("non-ASCII round trip mismatch: got %+v", cnRemote)
	}
}

func TestJWTTokenPair(t *testing.T) {
	secret := "unit-test-secret-key-2026"
	access, refresh, err := GenerateTokenPair(secret, time.Minute, time.Hour, 7, "alice", []string{"super_admin"}, 3)
	if err != nil {
		t.Fatalf("GenerateTokenPair failed: %v", err)
	}

	ac, err := ParseToken(secret, access)
	if err != nil || ac.UserID != 7 || ac.Username != "alice" || ac.TokenVersion != 3 || ac.TokenType != TokenTypeAccess {
		t.Fatalf("invalid access claims: %+v err=%v", ac, err)
	}

	rc, err := ParseToken(secret, refresh)
	if err != nil || rc.UserID != 7 || rc.TokenType != TokenTypeRefresh {
		t.Fatalf("invalid refresh claims: %+v err=%v", rc, err)
	}
}
