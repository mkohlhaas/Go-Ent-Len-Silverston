package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// PartyPerson holds person-specific attributes (subtype of Party).
type PartyPerson struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (PartyPerson) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the PartyPerson.
func (PartyPerson) Fields() []ent.Field {
	return []ent.Field{
		field.String("first_name").NotEmpty(),
		field.String("last_name").NotEmpty(),
		field.String("email").Optional().Nillable(),
		field.String("phone").Optional().Nillable(),
		field.Time("date_of_birth").Optional().Nillable(),
	}
}

// Edges of the PartyPerson.
// 1:1 back to the base Party (owns the foreign key).
func (PartyPerson) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("party", Party.Type).Required().Unique(),
	}
}

// Indexes of the PartyPerson.
func (PartyPerson) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email").Unique(),
	}
}
