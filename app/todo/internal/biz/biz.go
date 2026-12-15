package biz

import "github.com/google/wire"

// ProviderSet 提供 Todo 业务逻辑层依赖
var ProviderSet = wire.NewSet(NewTodoUseCase)
