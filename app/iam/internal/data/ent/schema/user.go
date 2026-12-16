package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// User 用户表（对标 gin-vue-admin SysUser，带软删除、默认角色、Token版本秒踢）
type User struct {
	ent.Schema
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("username").Unique().NotEmpty().MaxLen(64).Comment("登录用户名"),
		field.String("password_hash").NotEmpty().Sensitive().Comment("bcrypt 密码哈希"),
		field.String("nickname").Default("").MaxLen(64).Comment("昵称/真实姓名"),
		field.String("avatar").Default("").MaxLen(255).Comment("头像 URL"),
		field.String("phone").Default("").MaxLen(32).Comment("手机号"),
		field.String("email").Default("").MaxLen(128).Comment("邮箱"),
		field.Int8("status").Default(1).Comment("状态: 1-正常 0-禁用"),
		field.Int64("token_version").Default(1).Comment("Token 版本号，递增即秒踢所有旧 Token"),
		field.Int64("default_role_id").Default(0).Comment("当前默认激活角色 ID（支持多角色切换）"),
		field.Int64("dept_id").Default(0).Comment("所属部门 ID（0 表示未分配部门）"),
		field.String("remark").Default("").MaxLen(255).Comment("备注"),
		field.Time("deleted_at").Optional().Nillable().Comment("软删除时间"),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("roles", Role.Type),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("deleted_at"),
		index.Fields("status"),
		index.Fields("dept_id"),
	}
}
