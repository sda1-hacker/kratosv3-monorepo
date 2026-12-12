package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Permission struct {
	ent.Schema
}

func (Permission) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Permission) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("code").Unique().NotEmpty().MaxLen(64).Comment("权限码，如 rbac:role:create"),
		field.String("name").NotEmpty().MaxLen(64).Comment("权限名称"),
		field.String("operation").Unique().NotEmpty().MaxLen(128).Comment("对应 Kratos Operation"),
	}
}

func (Permission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("roles", Role.Type).Ref("permissions"),
	}
}
