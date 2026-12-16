package biz

import (
	"context"
	"log/slog"
	"slices"
	"strings"
	"time"

	todov1 "kratosv3-monorepo/api/todo/v1"
	"kratosv3-monorepo/pkg/auth"

	kerrors "github.com/go-kratos/kratos/v3/errors"
)

const (
	DataScopeAll    = "ALL"    // 全部数据可见
	DataScopeCustom = "CUSTOM" // 仅指定数据范围 ID 列表可见
	DataScopeSelf   = "SELF"   // 仅本人创建的记录可见
)

var (
	ErrTodoNotFound     = kerrors.NotFound(todov1.ErrorReason_TODO_NOT_FOUND.String(), "待办记录不存在或无权访问")
	ErrInvalidArgument  = kerrors.BadRequest(todov1.ErrorReason_INVALID_ARGUMENT.String(), "请求参数不合法")
	ErrPermissionDenied = kerrors.Forbidden(todov1.ErrorReason_PERMISSION_DENIED.String(), "当前角色无权操作该范围的数据")
)

// Todo 待办领域实体（黄金模板示例：演示软删除、所属范围 ID 与创建人归属）
type Todo struct {
	ID          int64     // 主键 ID
	Title       string    // 标题
	Description string    // 详细说明
	Done        bool      // 完成状态
	ScopeID     int64     // 所属数据范围 ID（可按业务映射为部门/租户/门店/仓库 ID，用于 CUSTOM 数据权限隔离）
	CreatedBy   int64     // 创建人 user_id（用于 SELF 数据权限隔离）
	CreatedAt   time.Time // 创建时间
	UpdatedAt   time.Time // 最后更新时间
}

// ListTodosParams 分页与条件查询参数
type ListTodosParams struct {
	Keyword  string // 标题或说明模糊关键词
	Done     *bool  // 可选完成状态过滤
	ScopeID  *int64 // 可选按数据范围 ID 筛选
	Page     int    // 页码（从 1 开始）
	PageSize int    // 每页条数（默认 20，最大 200）
}

// TodoRepo 数据访问接口（由 biz 定义、data 层基于 Ent 实现，所有查询方法均接收 op 实现统一数据权限隔离）
type TodoRepo interface {
	Create(ctx context.Context, item *Todo) (*Todo, error)
	GetByID(ctx context.Context, id int64, op *auth.Operator) (*Todo, error)
	List(ctx context.Context, params *ListTodosParams, op *auth.Operator) ([]*Todo, int64, error)
	Update(ctx context.Context, item *Todo, op *auth.Operator) (*Todo, error)
	SoftDelete(ctx context.Context, id int64, op *auth.Operator) error
}

// TodoUseCase Todo 核心业务用例
type TodoUseCase struct {
	repo TodoRepo
	log  *slog.Logger
}

func NewTodoUseCase(repo TodoRepo, logger *slog.Logger) *TodoUseCase {
	return &TodoUseCase{repo: repo, log: logger}
}

func (uc *TodoUseCase) Create(ctx context.Context, item *Todo) (*Todo, error) {
	item.Title = strings.TrimSpace(item.Title)
	if item.Title == "" {
		return nil, kerrors.BadRequest(todov1.ErrorReason_INVALID_ARGUMENT.String(), "标题不能为空")
	}

	op := operatorOrDefault(ctx)
	if err := normalizeAndCheckCreateScope(op, item); err != nil {
		return nil, err
	}
	item.CreatedBy = op.UserID

	created, err := uc.repo.Create(ctx, item)
	if err != nil {
		return nil, err
	}
	uc.log.InfoContext(ctx, "todo created",
		slog.Int64("todo_id", created.ID),
		slog.Int64("scope_id", created.ScopeID),
		slog.Int64("operator_id", op.UserID),
	)
	return created, nil
}

func (uc *TodoUseCase) Get(ctx context.Context, id int64) (*Todo, error) {
	if id <= 0 {
		return nil, ErrInvalidArgument
	}
	return uc.repo.GetByID(ctx, id, operatorOrDefault(ctx))
}

func (uc *TodoUseCase) List(ctx context.Context, params *ListTodosParams) ([]*Todo, int64, error) {
	return uc.repo.List(ctx, params, operatorOrDefault(ctx))
}

func (uc *TodoUseCase) Update(ctx context.Context, item *Todo) (*Todo, error) {
	item.Title = strings.TrimSpace(item.Title)
	if item.ID <= 0 || item.Title == "" {
		return nil, ErrInvalidArgument
	}
	op := operatorOrDefault(ctx)
	if err := checkUpdateScope(op, item.ScopeID); err != nil {
		return nil, err
	}
	return uc.repo.Update(ctx, item, op)
}

func (uc *TodoUseCase) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalidArgument
	}
	return uc.repo.SoftDelete(ctx, id, operatorOrDefault(ctx))
}

// operatorOrDefault 从上游 BFF 透传的 Global Metadata 中提取当前操作员；
// 若内部直调未携带 Metadata，则回退为安全默认 SELF 视角（UserID=0）。
func operatorOrDefault(ctx context.Context) *auth.Operator {
	if op, ok := auth.OperatorFromContext(ctx); ok && op != nil {
		return op
	}
	return &auth.Operator{DataScope: DataScopeSelf}
}

// normalizeAndCheckCreateScope 创建校验：
// 当操作员数据权限为 CUSTOM 时：
//   - 若未授权任何 scope_id，直接拒绝（防止创建出自己也看不见的孤儿记录）；
//   - 若请求未显式指定 scope_id（<=0），默认回填其首个已授权范围 op.ScopeIDs[0]；
//   - 若显式指定了 scope_id，则必须落在 op.ScopeIDs 内。
func normalizeAndCheckCreateScope(op *auth.Operator, item *Todo) error {
	if op == nil || op.DataScope != DataScopeCustom {
		return nil
	}
	if len(op.ScopeIDs) == 0 {
		return ErrPermissionDenied
	}
	if item.ScopeID <= 0 {
		item.ScopeID = op.ScopeIDs[0]
		return nil
	}
	if !slices.Contains(op.ScopeIDs, item.ScopeID) {
		return ErrPermissionDenied
	}
	return nil
}

// checkUpdateScope 更新校验：
// 当操作员数据权限为 CUSTOM 时：
//   - 若未授权任何 scope_id，直接拒绝；
//   - 若本次更新显式修改了 scope_id（>0），必须落在 op.ScopeIDs 内；
//   - 若未传 scope_id（<=0），data 层会保留原记录的 scope_id 不被覆盖为 0。
func checkUpdateScope(op *auth.Operator, scopeID int64) error {
	if op == nil || op.DataScope != DataScopeCustom {
		return nil
	}
	if len(op.ScopeIDs) == 0 {
		return ErrPermissionDenied
	}
	if scopeID > 0 && !slices.Contains(op.ScopeIDs, scopeID) {
		return ErrPermissionDenied
	}
	return nil
}
