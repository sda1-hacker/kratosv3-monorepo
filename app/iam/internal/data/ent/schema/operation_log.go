package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OperationLog 操作审计日志表（对标 gin-vue-admin SysOperationRecord，带 TraceID 联动 Jaeger）
type OperationLog struct {
	ent.Schema
}

func (OperationLog) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OperationLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("operator_id").Default(0).Comment("操作员 user_id"),
		field.String("username").Default("").MaxLen(64).Comment("操作员用户名"),
		field.String("operation").NotEmpty().MaxLen(128).Comment("Kratos Operation"),
		field.String("method").Default("").MaxLen(16).Comment("HTTP 方法"),
		field.String("path").Default("").MaxLen(255).Comment("HTTP 请求路径"),
		field.String("client_ip").Default("").MaxLen(64).Comment("客户端 IP"),
		field.Int32("status_code").Default(200).Comment("HTTP 状态码"),
		field.Int64("latency_ms").Default(0).Comment("耗时（毫秒）"),
		field.String("error_message").Default("").MaxLen(512).Comment("错误信息"),
		field.String("trace_id").Default("").MaxLen(64).Comment("OpenTelemetry TraceID，可直达 Jaeger"),
	}
}

func (OperationLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("operator_id"),
		index.Fields("operation"),
		index.Fields("trace_id"),
		index.Fields("created_at"),
	}
}
