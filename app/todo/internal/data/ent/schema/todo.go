package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Todo 黄金模板业务表（演示软删除、warehouse_id 仓库隔离字段与 created_by 操作员追踪）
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
		field.Int64("warehouse_id").Default(0).Comment("所属仓库 ID（用于 WMS CUSTOM 数据权限隔离）"),
		field.Int64("created_by").Default(0).Comment("创建人 user_id（用于 SELF 数据权限隔离）"),
		field.Time("deleted_at").Optional().Nillable().Comment("软删除时间"),
	}
}

func (Todo) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("warehouse_id"),
		index.Fields("created_by"),
		index.Fields("deleted_at"),
	}
}
