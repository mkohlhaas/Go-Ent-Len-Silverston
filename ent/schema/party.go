package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	mschema "party-learn/ent/mixin"
)

// Party holds the base party definition per Len Silverston's Party Model.
// A Party is any person or organization that can participate in relationships.
type Party struct {
	ent.Schema
}

// Mixin embeds the BaseMixin for timestamps.
func (Party) Mixin() []ent.Mixin {
	return []ent.Mixin{
		mschema.BaseMixin{},
	}
}

// Fields of the Party.
func (Party) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("type").NotEmpty(), // "person" or "organization"
	}
}

// Edges of the Party.
// Subtype extensions (1:1): Person and Organization.
// Relationships (M:1): PartyRel as from/to party.
// Roles (M:1): Roles played by this party.
func (Party) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("person", PartyPerson.Type).Ref("party"),
		edge.From("org", PartyOrg.Type).Ref("party"),
		edge.From("rels_from", PartyRel.Type).Ref("from_party"),
		edge.From("rels_to", PartyRel.Type).Ref("to_party"),
		edge.From("roles", Role.Type).Ref("party"),
	}
}

// Indexes of the Party.
func (Party) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("type"),
		index.Fields("name"),
	}
}
