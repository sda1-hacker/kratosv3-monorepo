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
	lastUpdated *Todo
}

func (m *mockTodoRepo) Create(_ context.Context, item *Todo) (*Todo, error) {
	cp := *item
	cp.ID = 1001
	m.lastCreated = &cp
	return &cp, nil
}

func (m *mockTodoRepo) Update(_ context.Context, item *Todo, _ *auth.Operator) (*Todo, error) {
	cp := *item
	m.lastUpdated = &cp
	return &cp, nil
}

func TestTodoUseCaseDataScope(t *testing.T) {
	repo := &mockTodoRepo{}
	uc := NewTodoUseCase(repo, slog.New(slog.NewTextHandler(os.Stdout, nil)))

	// 1. CUSTOM 权限（仅授权范围 1、2）：写入范围 1 放行并自动注入 CreatedBy
	customCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    88,
		Username:  "op_zhang",
		DataScope: DataScopeCustom,
		ScopeIDs:  []int64{1, 2},
	})
	created, err := uc.Create(customCtx, &Todo{Title: "跟进 1 号部门任务", ScopeID: 1})
	if err != nil {
		t.Fatalf("expected authorized scope 1 to succeed, got %v", err)
	}
	if created.CreatedBy != 88 {
		t.Fatalf("expected CreatedBy=88, got %d", created.CreatedBy)
	}

	// 2. CUSTOM 权限创建时未传 ScopeID（0）-> 自动默认回填首个授权范围 1，避免创建出不可见的孤儿记录
	defaulted, err := uc.Create(customCtx, &Todo{Title: "未显式指定范围的任务", ScopeID: 0})
	if err != nil {
		t.Fatalf("expected default scope fallback to succeed, got %v", err)
	}
	if defaulted.ScopeID != 1 {
		t.Fatalf("expected default ScopeID=1, got %d", defaulted.ScopeID)
	}

	// 3. CUSTOM 权限越权写入未授权范围 99 -> 必须拦截返回 403
	if _, err := uc.Create(customCtx, &Todo{Title: "越权任务", ScopeID: 99}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 for unauthorized scope 99, got %v", err)
	}

	// 4. CUSTOM 权限但未配置任何授权 ScopeIDs -> Create/Update 均必须拒绝返回 403
	emptyCustomCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    89,
		Username:  "op_empty",
		DataScope: DataScopeCustom,
		ScopeIDs:  nil,
	})
	if _, err := uc.Create(emptyCustomCtx, &Todo{Title: "空范围创建", ScopeID: 0}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 for empty CUSTOM ScopeIDs on Create, got %v", err)
	}
	if _, err := uc.Update(emptyCustomCtx, &Todo{ID: 1, Title: "空范围更新", ScopeID: 0}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 for empty CUSTOM ScopeIDs on Update, got %v", err)
	}

	// 5. CUSTOM 权限更新：不改 ScopeID（0）放行，越权改 ScopeID=99 拦截返回 403
	if _, err := uc.Update(customCtx, &Todo{ID: 1001, Title: "更新标题保留原范围", ScopeID: 0}); err != nil {
		t.Fatalf("expected update preserving scope to succeed, got %v", err)
	}
	if _, err := uc.Update(customCtx, &Todo{ID: 1001, Title: "越权改范围", ScopeID: 99}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 for unauthorized scope 99 on Update, got %v", err)
	}

	// 6. ALL 权限：写入任意范围放行
	allCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    1,
		Username:  "admin",
		DeptID:    1,
		DataScope: DataScopeAll,
	})
	if _, err := uc.Create(allCtx, &Todo{Title: "全局巡检任务", ScopeID: 99}); err != nil {
		t.Fatalf("expected ALL scope to allow scope 99, got %v", err)
	}

	// 7. SELF 权限员工（所属部门 4）创建时未传 ScopeID -> 自动回填 DeptID=4，确保上级主管（ScopeIDs=[2,4]）可见
	selfCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    301,
		Username:  "rd_dev",
		DeptID:    4,
		DataScope: DataScopeSelf,
	})
	selfCreated, err := uc.Create(selfCtx, &Todo{Title: "下属提交的需求", ScopeID: 0})
	if err != nil {
		t.Fatalf("expected SELF create to succeed, got %v", err)
	}
	if selfCreated.ScopeID != 4 || selfCreated.CreatedBy != 301 {
		t.Fatalf("expected auto-filled ScopeID=4 and CreatedBy=301, got ScopeID=%d CreatedBy=%d", selfCreated.ScopeID, selfCreated.CreatedBy)
	}

	// 8. CUSTOM 权限（授权范围 [3, 10]，操作员自身部门 10）未传 ScopeID -> 优先回填自身部门 10 而非排序首位 3
	mgrCtx := auth.WithOperator(context.Background(), &auth.Operator{
		UserID:    302,
		Username:  "dept_mgr",
		DeptID:    10,
		DataScope: DataScopeCustom,
		ScopeIDs:  []int64{3, 10},
	})
	mgrCreated, err := uc.Create(mgrCtx, &Todo{Title: "主管新建任务", ScopeID: 0})
	if err != nil {
		t.Fatalf("expected CUSTOM mgr create to succeed, got %v", err)
	}
	if mgrCreated.ScopeID != 10 {
		t.Fatalf("expected ScopeID to prefer operator DeptID=10, got %d", mgrCreated.ScopeID)
	}

	// 9. SELF 权限员工不可伪造其他部门的 ScopeID（Create / Update 均拒绝返回 403）
	if _, err := uc.Create(selfCtx, &Todo{Title: "伪造运营部门单", ScopeID: 3}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 when SELF user forges foreign scope_id on Create, got %v", err)
	}
	if _, err := uc.Update(selfCtx, &Todo{ID: 1001, Title: "伪造改部门", ScopeID: 3}); err == nil || kerrors.Code(err) != 403 {
		t.Fatalf("expected 403 when SELF user forges foreign scope_id on Update, got %v", err)
	}

	// 10. 缺失操作员上下文直接拒绝返回 401，防止落入 UserID=0 默认池
	if _, err := uc.Create(context.Background(), &Todo{Title: "无身份创建"}); err == nil || kerrors.Code(err) != 401 {
		t.Fatalf("expected 401 when operator metadata is missing, got %v", err)
	}
}
