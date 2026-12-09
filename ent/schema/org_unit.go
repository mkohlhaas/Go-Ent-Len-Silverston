package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// OrganizationUnit holds a division, business unit, department, or other
// organizational unit (Siebel S_ORG_EXT / S_DIVISION / S_BU).
type OrganizationUnit struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (OrganizationUnit) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the OrganizationUnit.
func (OrganizationUnit) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("code").Optional().Nillable(),
		field.String("unit_type").NotEmpty(), // "division", "business_unit", "department"
		field.String("description").Optional(),
		field.Bool("active").Default(true),
	}
}

// Edges of the OrganizationUnit.
// Self-referencing hierarchy: parent unit and child units.
// M:1 to the base Party that represents this organization.
// M:1 to Positions defined within this unit.
func (OrganizationUnit) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parent", OrganizationUnit.Type),
		edge.To("children", OrganizationUnit.Type),
		edge.To("party", Party.Type).Required().Unique(),
		edge.From("positions", Position.Type).Ref("org_unit"),
	}
}

// Indexes of the OrganizationUnit.
func (OrganizationUnit) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
		index.Fields("unit_type"),
	}
}
