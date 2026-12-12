package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type Role struct {
	ent.Schema
}

func (Role) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("code").Unique().NotEmpty().MaxLen(64).Comment("角色编码，如 super_admin / warehouse_manager"),
		field.String("name").NotEmpty().MaxLen(64).Comment("角色中文名"),
	}
}

func (Role) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("users", User.Type).Ref("roles"),
		// 多对多：Ent 会自动在 MySQL 中创建中间表 role_permissions
		edge.To("permissions", Permission.Type),
	}
}
