package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Quote holds a sales quote (Siebel S_QUOTE).
type Quote struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Quote) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Quote.
func (Quote) Fields() []ent.Field {
	return []ent.Field{
		field.String("quote_number").NotEmpty(),
		field.String("name").NotEmpty(),
		field.String("status").Default("draft"), // draft, submitted, accepted, rejected, expired
		field.Float("total_amount").Default(0),
		field.String("currency").Default("USD"),
		field.Time("expiration_date").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges of the Quote.
// M:1 to the Party (account / contact) receiving the quote.
// M:1 to the Party (sales rep) who owns the quote.
// M:N to QuoteItems.
// M:1 to the PriceList used for pricing.
func (Quote) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("account", Party.Type).Required(),
		edge.To("sales_rep", Party.Type),
		edge.From("items", QuoteItem.Type).Ref("quote"),
		edge.To("price_list", PriceList.Type),
	}
}

// Indexes of the Quote.
func (Quote) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("quote_number").Unique(),
		index.Fields("status"),
	}
}
