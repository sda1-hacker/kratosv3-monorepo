package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Menu 菜单与按钮权限表（对标 gin-vue-admin SysBaseMenu + MenuBtn，三合一树形结构）
type Menu struct {
	ent.Schema
}

func (Menu) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Menu) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("parent_id").Default(0).Comment("父菜单 ID（0 表示顶级目录）"),
		field.Int8("type").Default(2).Comment("类型: 1-目录 2-菜单页面 3-按钮"),
		field.String("name").Default("").MaxLen(64).Comment("Vue Router 路由名称"),
		field.String("path").Default("").MaxLen(128).Comment("前端路由路径"),
		field.String("component").Default("").MaxLen(128).Comment("前端组件路径，如 views/system/user/index.vue"),
		field.String("redirect").Default("").MaxLen(128).Comment("目录重定向路径"),
		field.String("title").NotEmpty().MaxLen(64).Comment("菜单/按钮展示标题"),
		field.String("icon").Default("").MaxLen(64).Comment("菜单图标"),
		field.String("perms_code").Default("").MaxLen(128).Comment("按钮权限标识，如 iam:user:create"),
		field.Int32("sort").Default(0).Comment("同级排序（升序）"),
		field.Bool("hidden").Default(false).Comment("是否在侧边栏隐藏"),
		field.Bool("keep_alive").Default(true).Comment("前端是否缓存页面"),
		field.Int8("status").Default(1).Comment("状态: 1-启用 0-禁用"),
	}
}

func (Menu) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("roles", Role.Type).Ref("menus"),
	}
}

func (Menu) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("parent_id", "sort"),
		index.Fields("type"),
	}
}
