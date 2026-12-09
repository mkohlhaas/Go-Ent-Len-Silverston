package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Order holds a sales order (Siebel S_ORDER).
type Order struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Order) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Order.
func (Order) Fields() []ent.Field {
	return []ent.Field{
		field.String("order_number").NotEmpty(),
		field.String("name").NotEmpty(),
		field.String("status").Default("open"), // open, submitted, fulfilled, cancelled
		field.Float("total_amount").Default(0),
		field.String("currency").Default("USD"),
		field.Time("order_date"),
		field.Time("fulfillment_date").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges of the Order.
// M:1 to the Party (account / contact) placing the order.
// M:1 to the Quote this order was converted from (optional).
// M:N to OrderItems.
func (Order) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("account", Party.Type).Required(),
		edge.To("quote", Quote.Type),
		edge.From("items", OrderItem.Type).Ref("order"),
	}
}

// Indexes of the Order.
func (Order) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("order_number").Unique(),
		index.Fields("status"),
		index.Fields("order_date"),
	}
}
