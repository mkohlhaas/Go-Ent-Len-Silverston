package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Position holds a job position within an organization (Siebel S_POSTN).
// Positions form a reporting hierarchy (reports-to) and can be assigned to people.
type Position struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Position) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Position.
func (Position) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("title").Optional(),
		field.String("code").Optional().Nillable(),
		field.Int("level").Default(1),
		field.Bool("active").Default(true),
	}
}

// Edges of the Position.
// Self-referencing reporting hierarchy: parent position and child positions.
// M:1 to the OrganizationUnit that owns this position.
// M:1 to the primary Party (person) assigned to this position.
// M:N to PositionAssignment records (position history).
func (Position) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parent", Position.Type),
		edge.To("children", Position.Type),
		edge.To("org_unit", OrganizationUnit.Type).Required(),
		edge.To("primary_party", Party.Type),
		edge.From("assignments", PositionAssignment.Type).Ref("position"),
	}
}

// Indexes of the Position.
func (Position) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
	}
}
