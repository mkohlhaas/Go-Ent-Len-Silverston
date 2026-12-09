package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// ProductCategory holds a hierarchical product category (Siebel S_PROD_CAT).
type ProductCategory struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (ProductCategory) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the ProductCategory.
func (ProductCategory) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("code").Optional().Nillable(),
		field.String("description").Optional(),
		field.Bool("active").Default(true),
	}
}

// Edges of the ProductCategory.
// Self-referencing hierarchy: parent category and child categories.
// M:N to Products in this category.
func (ProductCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parent", ProductCategory.Type),
		edge.To("children", ProductCategory.Type),
		edge.From("products", Product.Type).Ref("category"),
	}
}

// Indexes of the ProductCategory.
func (ProductCategory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
	}
}
