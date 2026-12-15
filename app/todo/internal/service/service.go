package service

import "github.com/google/wire"

// ProviderSet 提供 Todo gRPC 服务层依赖
var ProviderSet = wire.NewSet(NewTodoService)
