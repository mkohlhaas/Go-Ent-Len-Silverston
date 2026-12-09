package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	mschema "party-learn/ent/mixin"
)

// ActivityParty links a Party to an Activity (Siebel S_ACT_EMP).
type ActivityParty struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (ActivityParty) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the ActivityParty.
func (ActivityParty) Fields() []ent.Field {
	return []ent.Field{
		field.String("role").NotEmpty(), // "owner", "attendee", "cc", "bcc"
		field.Bool("primary").Default(false),
	}
}

// Edges of the ActivityParty.
// M:1 to Activity.
// M:1 to Party.
func (ActivityParty) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("activity", Activity.Type).Required(),
		edge.To("party", Party.Type).Required(),
	}
}

// Indexes of the ActivityParty.
func (ActivityParty) Indexes() []ent.Index {
	return []ent.Index{
	}
}
