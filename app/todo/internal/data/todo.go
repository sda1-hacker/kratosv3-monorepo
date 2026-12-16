package data

import (
	"context"
	"log/slog"
	"time"

	"kratosv3-monorepo/app/todo/internal/biz"
	"kratosv3-monorepo/app/todo/internal/data/ent"
	enttodo "kratosv3-monorepo/app/todo/internal/data/ent/todo"
	"kratosv3-monorepo/pkg/auth"
)

type todoRepo struct {
	data *Data
	log  *slog.Logger
}

func NewTodoRepo(d *Data, logger *slog.Logger) biz.TodoRepo {
	return &todoRepo{data: d, log: logger}
}

func (r *todoRepo) Create(ctx context.Context, item *biz.Todo) (*biz.Todo, error) {
	created, err := r.data.db.Todo.Create().
		SetTitle(item.Title).
		SetDescription(item.Description).
		SetDone(item.Done).
		SetScopeID(item.ScopeID).
		SetCreatedBy(item.CreatedBy).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return toBizTodo(created), nil
}

func (r *todoRepo) GetByID(ctx context.Context, id int64, op *auth.Operator) (*biz.Todo, error) {
	q := applyDataScope(
		r.data.db.Todo.Query().Where(enttodo.IDEQ(id), enttodo.DeletedAtIsNil()),
		op,
	)
	row, err := q.Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrTodoNotFound
		}
		return nil, err
	}
	return toBizTodo(row), nil
}

func (r *todoRepo) List(ctx context.Context, params *biz.ListTodosParams, op *auth.Operator) ([]*biz.Todo, int64, error) {
	q := applyDataScope(
		r.data.db.Todo.Query().Where(enttodo.DeletedAtIsNil()),
		op,
	)
	if params != nil {
		if params.Keyword != "" {
			q = q.Where(enttodo.Or(
				enttodo.TitleContains(params.Keyword),
				enttodo.DescriptionContains(params.Keyword),
			))
		}
		if params.Done != nil {
			q = q.Where(enttodo.DoneEQ(*params.Done))
		}
		if params.ScopeID != nil {
			q = q.Where(enttodo.ScopeIDEQ(*params.ScopeID))
		}
	}

	total, err := q.Clone().Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	page, pageSize := normalizePage(params)
	rows, err := q.Order(ent.Desc(enttodo.FieldID)).
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	res := make([]*biz.Todo, 0, len(rows))
	for _, row := range rows {
		res = append(res, toBizTodo(row))
	}
	return res, int64(total), nil
}

func (r *todoRepo) Update(ctx context.Context, item *biz.Todo, op *auth.Operator) (*biz.Todo, error) {
	// 先按数据权限校验目标记录可见性，防止越权修改其他范围/他人记录
	if _, err := r.GetByID(ctx, item.ID, op); err != nil {
		return nil, err
	}
	upd := r.data.db.Todo.UpdateOneID(item.ID).
		SetTitle(item.Title).
		SetDescription(item.Description).
		SetDone(item.Done)
	// 仅在调用方显式传入有效 scope_id 时才更新归属范围，避免部分更新将原 scope_id 覆盖成 0
	if item.ScopeID > 0 {
		upd = upd.SetScopeID(item.ScopeID)
	}
	updated, err := upd.Save(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrTodoNotFound
		}
		return nil, err
	}
	return toBizTodo(updated), nil
}

func (r *todoRepo) SoftDelete(ctx context.Context, id int64, op *auth.Operator) error {
	if _, err := r.GetByID(ctx, id, op); err != nil {
		return err
	}
	affected, err := r.data.db.Todo.Update().
		Where(enttodo.IDEQ(id), enttodo.DeletedAtIsNil()).
		SetDeletedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return err
	}
	if affected == 0 {
		return biz.ErrTodoNotFound
	}
	return nil
}

// applyDataScope 标准通用数据权限过滤模板（后续新增任意业务服务直接复用此模式）：
//   - ALL    : 不加过滤，查看全部数据
//   - CUSTOM : 仅允许查看 op.ScopeIDs 授权范围内的数据（如部门/门店/租户/仓库）
//   - SELF   : 仅允许查看本人创建的数据（created_by = op.UserID）
func applyDataScope(q *ent.TodoQuery, op *auth.Operator) *ent.TodoQuery {
	if op == nil {
		return q.Where(enttodo.IDEQ(-1)) // 兜底拒绝
	}
	switch op.DataScope {
	case biz.DataScopeAll:
		return q
	case biz.DataScopeCustom:
		if len(op.ScopeIDs) == 0 {
			return q.Where(enttodo.IDEQ(-1))
		}
		return q.Where(enttodo.ScopeIDIn(op.ScopeIDs...))
	default:
		return q.Where(enttodo.CreatedByEQ(op.UserID))
	}
}

func normalizePage(params *biz.ListTodosParams) (int, int) {
	page, pageSize := 1, 20
	if params != nil {
		if params.Page > 0 {
			page = params.Page
		}
		if params.PageSize > 0 {
			pageSize = params.PageSize
		}
		if pageSize > 200 {
			pageSize = 200
		}
	}
	return page, pageSize
}

func toBizTodo(row *ent.Todo) *biz.Todo {
	return &biz.Todo{
		ID:          row.ID,
		Title:       row.Title,
		Description: row.Description,
		Done:        row.Done,
		ScopeID:     row.ScopeID,
		CreatedBy:   row.CreatedBy,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}
