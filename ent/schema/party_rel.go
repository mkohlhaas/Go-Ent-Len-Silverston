package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// PartyRel holds a relationship between two parties (Silverston's PARTY_RELATIONSHIP).
// Examples: "employs", "subsidiary_of", "partner_of", "manages".
type PartyRel struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (PartyRel) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the PartyRel.
func (PartyRel) Fields() []ent.Field {
	return []ent.Field{
		field.String("relationship_type").NotEmpty(),
		field.Time("start_date").Optional().Nillable(),
		field.Time("end_date").Optional().Nillable(),
		field.Text("notes").Optional(),
	}
}

// Edges of the PartyRel.
// Both ends point to Party (from_party and to_party).
func (PartyRel) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("from_party", Party.Type).Required(),
		edge.To("to_party", Party.Type).Required(),
	}
}

// Indexes of the PartyRel.
func (PartyRel) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("relationship_type"),
	}
}
