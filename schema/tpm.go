package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// TPM holds the schema definition for the TPM entity.
type TPM struct {
	ent.Schema
}

// Fields of the TPM.
func (TPM) Fields() []ent.Field {
	return []ent.Field{
		field.Bool("is_present"),
		field.Bool("is_activated"),
		field.Bool("is_enabled"),
		field.Bool("is_owned"),
		field.String("version"),
	}
}

// Edges of the TPM.
func (TPM) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", Agent.Type).Unique().Ref("tpm").Required(),
	}
}
