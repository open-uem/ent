package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// GraphicsCard holds the schema definition for the GraphicsCard entity.
type GraphicsCard struct {
	ent.Schema
}

// Fields of the GraphicsCard.
func (GraphicsCard) Fields() []ent.Field {
	return []ent.Field{
		field.String("model").Optional(),
		field.String("vendor").Optional(),
		field.String("memory").Optional(),
		field.String("driver_version").Optional(),
	}
}

// Edges of the GraphicsCard.
func (GraphicsCard) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", Agent.Type).Unique().Ref("graphicscards").Required(),
	}
}
