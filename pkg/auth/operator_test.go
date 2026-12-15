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
		UserID:       42,
		Username:     "wms_admin",
		Roles:        []string{"warehouse_manager", "auditor"},
		DataScope:    "CUSTOM",
		WarehouseIDs: []int64{10, 20, 30},
	}

	// 1. 同进程内读取
	ctx := WithOperator(context.Background(), orig)
	got, ok := OperatorFromContext(ctx)
	if !ok || got.UserID != orig.UserID || got.DataScope != "CUSTOM" || !slices.Equal(got.WarehouseIDs, orig.WarehouseIDs) {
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
	if remoteOp.UserID != 42 || remoteOp.Username != "wms_admin" ||
		!slices.Equal(remoteOp.Roles, []string{"warehouse_manager", "auditor"}) ||
		remoteOp.DataScope != "CUSTOM" ||
		!slices.Equal(remoteOp.WarehouseIDs, []int64{10, 20, 30}) {
		t.Fatalf("downstream operator mismatch: got %+v", remoteOp)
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
