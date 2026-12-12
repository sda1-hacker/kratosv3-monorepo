package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

type User struct {
	ent.Schema
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("username").Unique().NotEmpty().MaxLen(64),
		field.String("password_hash").NotEmpty().Sensitive(),
		field.Int8("status").Default(1).Comment("1-正常 0-禁用"),
		field.Int64("token_version").Default(1).Comment("Token版本号，递增即可秒踢所有旧Token"),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		// 多对多：Ent 会自动在 MySQL 中创建中间表 user_roles
		edge.To("roles", Role.Type),
	}
}
