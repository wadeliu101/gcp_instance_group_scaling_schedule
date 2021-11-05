package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// ModActivityArticle holds the schema definition for the ModActivityArticle entity.
type ModActivityArticle struct {
	ent.Schema
}

// Annotations of the ModActivityBasic.
func (ModActivityArticle) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "mod_activity_article"},
	}
}

// Fields of the ModActivityArticle.
func (ModActivityArticle) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64("id").StorageKey("iId"),
		field.Enum("iArticleType").Values("0", "1").StorageKey("iArticleType"),
		field.Int64("iCategoryId").StorageKey("iCategoryId"),
		field.Int64("iDepartmentId").StorageKey("iDepartmentId"),
		field.Uint64("iOnLineTime").StorageKey("iOnLineTime"),
		field.Uint64("iOffLineTime").StorageKey("iOffLineTime"),
		field.Enum("iStatus").Values("0", "1").StorageKey("iStatus"),
		field.Bool("bDel").StorageKey("bDel"),
		field.Bool("bTop").StorageKey("bTop"),
		field.String("vImg").StorageKey("vImg"),
		field.String("vTag").StorageKey("vTag"),
		field.String("vLink").StorageKey("vLink"),
		field.String("vTitle").StorageKey("vTitle"),
		field.String("vTitle_EN").StorageKey("vTitle_EN"),
		field.Enum("iPermission").Values("1", "2").StorageKey("iPermission"),
		field.String("vPermissionContent").StorageKey("vPermissionContent"),
		field.Int("iPushNum").StorageKey("iPushNum"),
		field.Int("iPushReadNum").StorageKey("iPushReadNum"),
		field.Uint64("iUpdateTime").StorageKey("iUpdateTime"),
		field.Uint64("iCreateTime").StorageKey("iCreateTime"),
	}
}

// Edges of the ModActivityArticle.
func (ModActivityArticle) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("ModActivityBasic", ModActivityBasic.Type).Ref("ModActivityArticle"),
	}
}
