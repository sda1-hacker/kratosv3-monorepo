package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Api 后端接口权限表（对标 gin-vue-admin SysApi，以 Kratos Operation 为唯一鉴权键）
type Api struct {
	ent.Schema
}

func (Api) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Api) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("group").NotEmpty().MaxLen(64).Comment("接口分组，如 用户管理 / 角色管理"),
		field.String("operation").Unique().NotEmpty().MaxLen(128).Comment("Kratos Operation 唯一标识"),
		field.String("method").Default("POST").MaxLen(16).Comment("HTTP 方法，仅作后台展示"),
		field.String("path").Default("").MaxLen(128).Comment("HTTP 路径，仅作后台展示"),
		field.String("description").Default("").MaxLen(255).Comment("接口中文说明"),
	}
}

func (Api) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("roles", Role.Type).Ref("apis"),
	}
}

func (Api) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("group"),
	}
}
