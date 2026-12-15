package server

import "github.com/google/wire"

// ProviderSet 提供 Todo 服务端依赖（gRPC Server 与 Nacos 服务注册器）
var ProviderSet = wire.NewSet(NewGRPCServer, NewRegistrar)
