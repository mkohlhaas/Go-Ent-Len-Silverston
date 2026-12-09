package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Product holds a sellable or serviceable product (Siebel S_PRODUCT).
type Product struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Product) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Product.
func (Product) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("code").Optional().Nillable(),
		field.String("description").Optional(),
		field.String("product_type").NotEmpty(), // "good", "service", "bundle"
		field.Float("list_price").Default(0),
		field.String("currency").Default("USD"),
		field.Bool("active").Default(true),
	}
}

// Edges of the Product.
// M:1 to ProductCategory.
// M:N to PriceListItems.
// M:N to Assets (instances of this product).
func (Product) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("category", ProductCategory.Type).Required(),
		edge.From("price_items", PriceListItem.Type).Ref("product"),
		edge.From("assets", Asset.Type).Ref("product"),
	}
}

// Indexes of the Product.
func (Product) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
		index.Fields("product_type"),
	}
}
