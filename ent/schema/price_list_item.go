package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	mschema "party-learn/ent/mixin"
)

// PriceListItem holds a product price within a price list (Siebel S_PRICE_LIST_ITEM).
type PriceListItem struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (PriceListItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the PriceListItem.
func (PriceListItem) Fields() []ent.Field {
	return []ent.Field{
		field.Float("price"),
		field.String("currency").Default("USD"),
		field.Time("start_date"),
		field.Time("end_date").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges of the PriceListItem.
// M:1 to PriceList.
// M:1 to Product.
func (PriceListItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("price_list", PriceList.Type).Required(),
		edge.To("product", Product.Type).Required(),
	}
}

// Indexes of the PriceListItem.
func (PriceListItem) Indexes() []ent.Index {
	return []ent.Index{
	}
}
