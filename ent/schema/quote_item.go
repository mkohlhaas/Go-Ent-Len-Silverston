package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	mschema "party-learn/ent/mixin"
)

// QuoteItem holds a line item within a quote (Siebel S_QUOTE_ITEM).
type QuoteItem struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (QuoteItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the QuoteItem.
func (QuoteItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int("quantity").Default(1),
		field.Float("unit_price").Default(0),
		field.Float("line_total").Default(0),
		field.String("currency").Default("USD"),
		field.String("description").Optional(),
	}
}

// Edges of the QuoteItem.
// M:1 to Quote.
// M:1 to Product.
func (QuoteItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("quote", Quote.Type).Required(),
		edge.To("product", Product.Type).Required(),
	}
}

// Indexes of the QuoteItem.
func (QuoteItem) Indexes() []ent.Index {
	return []ent.Index{
	}
}
