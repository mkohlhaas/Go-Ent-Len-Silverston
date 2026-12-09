package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	mschema "party-learn/ent/mixin"
)

// PositionAssignment links a Party (person) to a Position for a date range
// (Siebel S_POSTN_CON). A person can hold multiple positions over time.
type PositionAssignment struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (PositionAssignment) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the PositionAssignment.
func (PositionAssignment) Fields() []ent.Field {
	return []ent.Field{
		field.Time("start_date"),
		field.Time("end_date").Optional().Nillable(),
		field.Bool("primary").Default(false),
		field.String("reason").Optional(),
	}
}

// Edges of the PositionAssignment.
func (PositionAssignment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("position", Position.Type).Required(),
		edge.To("party", Party.Type).Required(),
	}
}

// Indexes of the PositionAssignment.
func (PositionAssignment) Indexes() []ent.Index {
	return []ent.Index{
	}
}
