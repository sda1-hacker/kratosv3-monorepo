package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Todo 黄金模板业务表（演示软删除、scope_id 通用数据范围隔离与 created_by 操作员追踪）
type Todo struct {
	ent.Schema
}

func (Todo) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Todo) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.String("title").NotEmpty().MaxLen(128).Comment("待办标题"),
		field.String("description").Default("").MaxLen(512).Comment("详细说明"),
		field.Bool("done").Default(false).Comment("是否已完成"),
		field.Int64("scope_id").Default(0).Comment("所属数据范围 ID（用于 CUSTOM 数据权限隔离，如部门/租户/门店/仓库 ID）"),
		field.Int64("created_by").Default(0).Comment("创建人 user_id（用于 SELF 数据权限隔离）"),
		field.Time("deleted_at").Optional().Nillable().Comment("软删除时间"),
	}
}

func (Todo) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("scope_id"),
		index.Fields("created_by"),
		index.Fields("deleted_at"),
	}
}
