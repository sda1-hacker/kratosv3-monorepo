package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Department 组织/部门树形表（支撑用户归属部门及 DEPT / DEPT_AND_CHILD / CUSTOM 数据权限隔离）
type Department struct {
	ent.Schema
}

func (Department) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (Department) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id"),
		field.Int64("parent_id").Default(0).Comment("父部门 ID（0 表示顶级组织）"),
		field.String("name").NotEmpty().MaxLen(64).Comment("部门名称"),
		field.String("code").Default("").MaxLen(64).Comment("部门编码（选填，如 HQ / RD / OPS）"),
		field.String("leader").Default("").MaxLen(64).Comment("部门负责人"),
		field.String("phone").Default("").MaxLen(32).Comment("联系电话"),
		field.String("email").Default("").MaxLen(128).Comment("联系邮箱"),
		field.Int32("sort").Default(0).Comment("同级排序（升序）"),
		field.Int8("status").Default(1).Comment("状态: 1-启用 0-禁用"),
		field.String("remark").Default("").MaxLen(255).Comment("备注"),
	}
}

func (Department) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("parent_id", "sort"),
		index.Fields("status"),
	}
}
