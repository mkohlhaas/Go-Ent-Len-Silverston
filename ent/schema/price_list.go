package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// PriceList holds a price list (Siebel S_PRICE_LIST).
type PriceList struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (PriceList) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the PriceList.
func (PriceList) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("code").Optional().Nillable(),
		field.String("description").Optional(),
		field.String("currency").Default("USD"),
		field.Time("start_date"),
		field.Time("end_date").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges of the PriceList.
// M:N to PriceListItems.
func (PriceList) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("items", PriceListItem.Type).Ref("price_list"),
	}
}

// Indexes of the PriceList.
func (PriceList) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
		index.Fields("currency"),
	}
}
