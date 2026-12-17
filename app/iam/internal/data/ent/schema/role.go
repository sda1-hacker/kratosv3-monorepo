package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Role 角色表（对标 gin-vue-admin SysAuthority，支持角色树、默认首页与通用资源范围数据权限）
type Role struct {
	ent.Schema
}

func (Role) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("parent_id").Default(0).Comment("父角色 ID（0 表示顶级角色）"),
		field.String("code").Unique().NotEmpty().MaxLen(64).Comment("角色唯一编码，如 super_admin / operator"),
		field.String("name").NotEmpty().MaxLen(64).Comment("角色名称"),
		field.String("default_router").Default("/dashboard").MaxLen(128).Comment("登录后默认首页路由"),
		field.String("data_scope").Default("ALL").MaxLen(32).Comment("数据权限: ALL-全部 / DEPT_AND_CHILD-本部门及以下 / DEPT-仅本部门 / CUSTOM-指定部门 / SELF-仅本人"),
		field.JSON("scope_ids", []int64{}).Optional().Comment("当 data_scope=CUSTOM 时授权的数据范围 ID 列表（如部门/门店/租户/仓库 ID）"),
		field.Int32("sort").Default(0).Comment("排序值"),
		field.Int8("status").Default(1).Comment("状态: 1-启用 0-禁用"),
		field.String("remark").Default("").MaxLen(255).Comment("备注"),
	}
}

func (Role) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("users", User.Type).Ref("roles"),
		edge.To("menus", Menu.Type),
		edge.To("apis", Api.Type),
	}
}

func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("parent_id"),
		index.Fields("status"),
	}
}
