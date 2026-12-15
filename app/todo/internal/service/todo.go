package service

import (
	"context"
	"time"

	todov1 "kratosv3-monorepo/api/todo/v1"
	"kratosv3-monorepo/app/todo/internal/biz"
)

// TodoService 实现 todov1.TodoServiceServer gRPC 接口
type TodoService struct {
	todov1.UnimplementedTodoServiceServer
	uc *biz.TodoUseCase
}

func NewTodoService(uc *biz.TodoUseCase) *TodoService {
	return &TodoService{uc: uc}
}

func (s *TodoService) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.TodoInfo, error) {
	item, err := s.uc.Create(ctx, &biz.Todo{
		Title:       req.GetTitle(),
		Description: req.GetDescription(),
		WarehouseID: req.GetWarehouseId(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoTodo(item), nil
}

func (s *TodoService) GetTodo(ctx context.Context, req *todov1.GetTodoRequest) (*todov1.TodoInfo, error) {
	item, err := s.uc.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return toProtoTodo(item), nil
}

func (s *TodoService) ListTodos(ctx context.Context, req *todov1.ListTodosRequest) (*todov1.ListTodosReply, error) {
	params := &biz.ListTodosParams{
		Keyword:  req.GetKeyword(),
		Page:     int(req.GetPage()),
		PageSize: int(req.GetPageSize()),
	}
	if req.Done != nil {
		d := req.GetDone()
		params.Done = &d
	}
	if req.WarehouseId != nil {
		wid := req.GetWarehouseId()
		params.WarehouseID = &wid
	}

	items, total, err := s.uc.List(ctx, params)
	if err != nil {
		return nil, err
	}
	pbItems := make([]*todov1.TodoInfo, 0, len(items))
	for _, item := range items {
		pbItems = append(pbItems, toProtoTodo(item))
	}
	return &todov1.ListTodosReply{Items: pbItems, Total: total}, nil
}

func (s *TodoService) UpdateTodo(ctx context.Context, req *todov1.UpdateTodoRequest) (*todov1.TodoInfo, error) {
	item, err := s.uc.Update(ctx, &biz.Todo{
		ID:          req.GetId(),
		Title:       req.GetTitle(),
		Description: req.GetDescription(),
		Done:        req.GetDone(),
		WarehouseID: req.GetWarehouseId(),
	})
	if err != nil {
		return nil, err
	}
	return toProtoTodo(item), nil
}

func (s *TodoService) DeleteTodo(ctx context.Context, req *todov1.DeleteTodoRequest) (*todov1.EmptyReply, error) {
	if err := s.uc.Delete(ctx, req.GetId()); err != nil {
		return nil, err
	}
	return &todov1.EmptyReply{}, nil
}

func toProtoTodo(t *biz.Todo) *todov1.TodoInfo {
	if t == nil {
		return nil
	}
	return &todov1.TodoInfo{
		Id:          t.ID,
		Title:       t.Title,
		Description: t.Description,
		Done:        t.Done,
		WarehouseId: t.WarehouseID,
		CreatedBy:   t.CreatedBy,
		CreatedAt:   t.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   t.UpdatedAt.Format(time.RFC3339),
	}
}
