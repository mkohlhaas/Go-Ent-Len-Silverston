package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	mschema "party-learn/ent/mixin"
)

// OrderItem holds a line item within an order (Siebel S_ORDER_ITEM).
type OrderItem struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (OrderItem) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the OrderItem.
func (OrderItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int("quantity").Default(1),
		field.Float("unit_price").Default(0),
		field.Float("line_total").Default(0),
		field.String("currency").Default("USD"),
		field.String("description").Optional(),
		field.String("fulfillment_status").Default("pending"), // pending, shipped, cancelled
	}
}

// Edges of the OrderItem.
// M:1 to Order.
// M:1 to Product.
// M:1 to Asset (if this order creates/fulfills an asset).
func (OrderItem) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("order", Order.Type).Required(),
		edge.To("product", Product.Type).Required(),
		edge.To("asset", Asset.Type),
	}
}

// Indexes of the OrderItem.
func (OrderItem) Indexes() []ent.Index {
	return []ent.Index{
	}
}
