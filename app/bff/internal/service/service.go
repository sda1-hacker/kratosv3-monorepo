package service

import "github.com/google/wire"

// ProviderSet 提供 BFF HTTP 服务处理器（新增下游业务路由时在此追加）
var ProviderSet = wire.NewSet(NewAuthService, NewTodoService)
