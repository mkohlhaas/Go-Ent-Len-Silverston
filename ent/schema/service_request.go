package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// ServiceRequest holds a service request, case, or ticket (Siebel S_SRV_REQ).
type ServiceRequest struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (ServiceRequest) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the ServiceRequest.
func (ServiceRequest) Fields() []ent.Field {
	return []ent.Field{
		field.String("sr_number").NotEmpty(),
		field.String("subject").NotEmpty(),
		field.String("sr_type").NotEmpty(), // "question", "problem", "complaint", "request"
		field.String("severity").Default("3"), // "1", "2", "3", "4"
		field.String("status").Default("open"), // open, assigned, closed, resolved
		field.Text("description").Optional(),
		field.Time("due_date").Optional().Nillable(),
		field.Time("closed_date").Optional().Nillable(),
		field.Bool("active").Default(true),
	}
}

// Edges of the ServiceRequest.
// M:1 to the Party (customer) who submitted the request.
// M:1 to the Party (agent / owner) assigned to resolve it.
// M:N to Activities related to this service request.
// M:1 to the Asset involved (if applicable).
// M:1 to the OrganizationUnit that owns this SR.
func (ServiceRequest) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("customer", Party.Type).Required(),
		edge.To("owner", Party.Type),
		edge.From("activities", Activity.Type).Ref("service_request"),
		edge.To("asset", Asset.Type),
		edge.To("org_unit", OrganizationUnit.Type),
	}
}

// Indexes of the ServiceRequest.
func (ServiceRequest) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("sr_number").Unique(),
		index.Fields("sr_type"),
		index.Fields("status"),
	}
}
