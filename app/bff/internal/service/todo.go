package service

import (
	"context"

	bffv1 "kratosv3-monorepo/api/bff/v1"
	todov1 "kratosv3-monorepo/api/todo/v1"
)

// TodoService 实现 bffv1.TodoServiceHTTPServer，演示新业务微服务在 BFF 网关层的极简聚合转发模板。
// 上游 JWT 验签、动态 API RBAC 鉴权、WMS 数据权限 Metadata 透传与异步操作审计已由 BFF 中间件统一完成。
type TodoService struct {
	todo todov1.TodoServiceClient
}

var _ bffv1.TodoServiceHTTPServer = (*TodoService)(nil)

func NewTodoService(todo todov1.TodoServiceClient) *TodoService {
	return &TodoService{todo: todo}
}

func (s *TodoService) ListTodos(ctx context.Context, req *todov1.ListTodosRequest) (*todov1.ListTodosReply, error) {
	return s.todo.ListTodos(ctx, req)
}

func (s *TodoService) GetTodo(ctx context.Context, req *todov1.GetTodoRequest) (*todov1.TodoInfo, error) {
	return s.todo.GetTodo(ctx, req)
}

func (s *TodoService) CreateTodo(ctx context.Context, req *todov1.CreateTodoRequest) (*todov1.TodoInfo, error) {
	return s.todo.CreateTodo(ctx, req)
}

func (s *TodoService) UpdateTodo(ctx context.Context, req *todov1.UpdateTodoRequest) (*todov1.TodoInfo, error) {
	return s.todo.UpdateTodo(ctx, req)
}

func (s *TodoService) DeleteTodo(ctx context.Context, req *todov1.DeleteTodoRequest) (*todov1.EmptyReply, error) {
	return s.todo.DeleteTodo(ctx, req)
}
