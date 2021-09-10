package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ModActivityBasic holds the schema definition for the ModActivityBasic entity.
type ModActivityBasic struct {
	ent.Schema
}

// Annotations of the ModActivityBasic.
func (ModActivityBasic) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "mod_activity_basic"},
	}
}

// Fields of the ModActivityBasic.
func (ModActivityBasic) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("iId"),
		field.String("vBudgetName").StorageKey("vBudgetName"),
		field.Int64("iBudgetId").StorageKey("iBudgetId"),
		field.Enum("iType").Values("1", "2", "3", "4", "5", "6", "7", "8", "9", "10").StorageKey("iType"),
		field.Int64("iDepartmentId").StorageKey("iDepartmentId"),
		field.Uint64("iArticleId").StorageKey("iArticleId"),
		field.Int("iTimes").StorageKey("iTimes"),
		field.Int("iError").StorageKey("iError"),
		field.Int("iBonus").StorageKey("iBonus"),
		field.String("vPassword").StorageKey("vPassword"),
		field.Int("iStatus").StorageKey("iStatus"),
		field.Int("iOrder").StorageKey("iOrder"),
		field.String("vRequired").StorageKey("vRequired"),
		field.String("vImg").StorageKey("vImg"),
		field.String("vTitle").StorageKey("vTitle"),
		field.String("vTitle_EN").StorageKey("vTitle_EN"),
		field.String("vContent").StorageKey("vContent"),
		field.String("vContent_EN").StorageKey("vContent_EN"),
		field.Uint64("iOpenTime").StorageKey("iOpenTime"),
		field.Uint64("iCloseTime").StorageKey("iCloseTime"),
		field.Uint64("iUpdateTime").StorageKey("iUpdateTime"),
		field.Uint64("iCreateTime").StorageKey("iCreateTime"),
	}
}

// Edges of the ModActivityBasic.
func (ModActivityBasic) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", ModActivityArticle.Type).Ref("ModActivityBasic").Field("iArticleId").Unique().Required(),
	}
}
