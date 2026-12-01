package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Firewall holds the schema definition for the Firewall entity.
type Firewall struct {
	ent.Schema
}

// Fields of the Firewall.
func (Firewall) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
		field.Bool("is_active"),
	}
}

// Edges of the Firewall.
func (Firewall) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", Agent.Type).Unique().Ref("firewall").Required(),
	}
}
