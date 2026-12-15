package biz

import (
	"context"
	"log/slog"
	"os"
	"testing"

	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
)

type mockTodoRepo struct {
	TodoRepo
	lastCreated *Todo
}

func (m *mockTodoRepo) Create(_ context.Context, item *Todo) (*Todo, error) {
	cp := *item
	cp.ID = 1001
	m.lastCreated = &cp
	return &cp, nil
}

func TestTodoUseCaseWarehouseDataScope(t *testing.T) {
	repo := &mockTodoRepo{}
	uc := NewTodoUseCase(repo, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// 1. CUSTOM 权限（仅授权仓库 1、2）：写入仓库 1 放行并自动注入 CreatedBy
	customCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:       88,
		Username:     "wh_zhang",
		DataScope:    DataScopeCustom,
		WarehouseIDs: []int64{1, 2},
	})
	created, err := uc.Create(customCtx, &Todo{Title: "盘点 A 区货架", WarehouseID: 1})
	if err != nil {
		t.Fatalf("expected authorized warehouse 1 to succeed, got %v", err)
	}
	if created.CreatedBy != 88 {
		t.Fatalf("expected CreatedBy=88, got %d", created.CreatedBy)
	}

	// 2. CUSTOM 权限越权写入未授权仓库 99 -> 必须拦截返回 403
	if _, err := uc.Create(customCtx, &Todo{Title: "越权盘点", WarehouseID: 99}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 for unauthorized warehouse 99, got %v", err)
	}

	// 3. ALL 权限：写入任意仓库放行
	allCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    1,
		Username:  "admin",
		DataScope: DataScopeAll,
	})
	if _, err := uc.Create(allCtx, &Todo{Title: "全仓巡检", WarehouseID: 99}); err != nil {
		t.Fatalf("expected ALL scope to allow warehouse 99, got %v", err)
	}
}
