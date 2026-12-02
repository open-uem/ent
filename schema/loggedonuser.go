package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// LoggedOnUser holds the schema definition for the LoggedOnUser entity.
type LoggedOnUser struct {
	ent.Schema
}

// Fields of the LoggedOnUser.
func (LoggedOnUser) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").Optional(),
		field.Time("last_logon").Optional(),
	}
}

// Indexes of the LoggedOnUser.
func (LoggedOnUser) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").Edges("owner").Unique(),
	}
}

// Edges of the LoggedOnUser.
func (LoggedOnUser) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", Agent.Type).Unique().Ref("loggedonusers").Required(),
	}
}
