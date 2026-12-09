package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// PartyOrg holds organization-specific attributes (subtype of Party).
type PartyOrg struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (PartyOrg) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the PartyOrg.
func (PartyOrg) Fields() []ent.Field {
	return []ent.Field{
		field.String("legal_name").NotEmpty(),
		field.String("tax_id").Optional().Nillable(),
		field.String("industry").Optional().Nillable(),
		field.String("website").Optional().Nillable(),
	}
}

// Edges of the PartyOrg.
// 1:1 back to the base Party (owns the foreign key).
func (PartyOrg) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("party", Party.Type).Required().Unique(),
	}
}

// Indexes of the PartyOrg.
func (PartyOrg) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tax_id").Unique(),
	}
}
