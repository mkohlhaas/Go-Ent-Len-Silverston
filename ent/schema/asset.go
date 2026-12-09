package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Asset holds an installed-base asset — a specific instance of a product
// owned by a party (Siebel S_ASSET).
type Asset struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Asset) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Asset.
func (Asset) Fields() []ent.Field {
	return []ent.Field{
		field.String("serial_number").Optional().Nillable(),
		field.String("description").Optional(),
		field.Time("purchase_date").Optional().Nillable(),
		field.Float("purchase_price").Default(0),
		field.String("status").Default("active"), // active, retired, lost, stolen
		field.String("location").Optional(),
		field.Bool("active").Default(true),
	}
}

// Edges of the Asset.
// M:1 to the Product this asset is an instance of.
// M:1 to the Party (owner) of this asset.
func (Asset) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("product", Product.Type).Required(),
		edge.To("owner", Party.Type).Required(),
	}
}

// Indexes of the Asset.
func (Asset) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("serial_number").Unique(),
		index.Fields("status"),
	}
}
