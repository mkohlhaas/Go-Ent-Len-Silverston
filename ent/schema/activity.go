package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Activity holds a task, call, meeting, email, or other activity
// (Siebel S_ACTION / S_ACT_EMP / S_ACT_REQ).
type Activity struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Activity) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Activity.
func (Activity) Fields() []ent.Field {
	return []ent.Field{
		field.String("subject").NotEmpty(),
		field.String("activity_type").NotEmpty(), // "task", "call", "meeting", "email"
		field.String("priority").Default("medium"), // low, medium, high
		field.String("status").Default("open"), // open, completed, cancelled
		field.Text("description").Optional(),
		field.Time("due_date").Optional().Nillable(),
		field.Time("start_date").Optional().Nillable(),
		field.Time("end_date").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges of the Activity.
// M:1 to the Party (owner / primary responsible person).
// M:N to ActivityParty (other parties involved).
// M:1 to ServiceRequest if this activity is part of a case.
func (Activity) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("owner", Party.Type).Required(),
		edge.From("activity_parties", ActivityParty.Type).Ref("activity"),
		edge.To("service_request", ServiceRequest.Type),
	}
}

// Indexes of the Activity.
func (Activity) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("activity_type"),
		index.Fields("status"),
		index.Fields("due_date"),
	}
}
