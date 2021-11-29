package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ModPushSettings holds the schema definition for the ModPushSettings entity.
type ModPushSettings struct {
	ent.Schema
}

// Annotations of the ModPushSettings.
func (ModPushSettings) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "mod_push_settings"},
	}
}

// Fields of the ModPushSettings.
func (ModPushSettings) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("iId"),
		field.Int64("iMemberId").StorageKey("iMemberId"),
		field.Int64("iDepartmentId").StorageKey("iDepartmentId"),
		field.String("vPushName").StorageKey("vPushName"),
		field.Enum("iPushTarget").Values("1", "2", "3", "4", "5").StorageKey("iPushTarget"),
		field.Int64("iCitizenGroupId").StorageKey("iCitizenGroupId"),
		field.Int64("iCategoryId").StorageKey("iCategoryId"),
		field.Int64("iTagId").StorageKey("iTagId"),
		field.String("vMobile").StorageKey("vMobile"),
		field.Text("vPushContent").StorageKey("vPushContent"),
		field.Uint64("iArticleId").StorageKey("iArticleId"),
		field.String("vPushChannel").StorageKey("vPushChannel"),
		field.Int("iPushNumber").StorageKey("iPushNumber"),
		field.Int("iPushedNumber").StorageKey("iPushedNumber"),
		field.Int("iPushInterval").StorageKey("iPushInterval"),
		field.Int("iPushIntervalSeconds").StorageKey("iPushIntervalSeconds"),
		field.Enum("iIntervalType").Values("0", "1", "2").StorageKey("iIntervalType"),
		field.Int("iPushTimeType").StorageKey("iPushTimeType"),
		field.Uint64("iPushTime").StorageKey("iPushTime"),
		field.Int("iPushValidType").StorageKey("iPushValidType"),
		field.Int("iPushValidTimes").StorageKey("iPushValidTimes"),
		field.Int("iPushValidTimeSeconds").StorageKey("iPushValidTimeSeconds"),
		field.Enum("iPushValidTimesType").Values("0", "1", "2").StorageKey("iPushValidTimesType"),
		field.Int("iPushValidDate").StorageKey("iPushValidDate"),
		field.Enum("iStatus").Values("0", "1", "2").StorageKey("iStatus"),
		field.Bool("bDel").StorageKey("bDel"),
		field.Uint64("iUpdateTime").StorageKey("iUpdateTime"),
		field.Uint64("iCreateTime").StorageKey("iCreateTime"),
	}
}

// Edges of the ModPushSettings.
func (ModPushSettings) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("ModActivityArticle", ModActivityArticle.Type).Field("iArticleId").Required().Unique(),
	}
}
