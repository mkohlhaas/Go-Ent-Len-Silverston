package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Role holds a role that a Party plays in a given context (Silverston's PARTY_ROLE).
// A party can play many roles (customer, employee, vendor, etc.).
type Role struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Role) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Role.
func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.String("role_type").NotEmpty(), // "customer", "employee", "vendor", "supplier"
		field.String("context").Optional(),   // e.g. "region_north", "product_line_x"
		field.Bool("is_primary").Default(false),
		field.Time("start_date").Optional().Nillable(),
		field.Time("end_date").Optional().Nillable(),
	}
}

// Edges of the Role.
// M:1 back to the Party that plays this role.
func (Role) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("party", Party.Type).Required(),
	}
}

// Indexes of the Role.
func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("role_type"),
	}
}
