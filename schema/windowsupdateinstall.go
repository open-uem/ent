package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// WindowsUpdateInstall holds the schema definition for the WindowsUpdateInstall entity.
type WindowsUpdateInstall struct {
	ent.Schema
}

// Fields of the WindowsUpdateInstall.
func (WindowsUpdateInstall) Fields() []ent.Field {
	return []ent.Field{
		field.String("update_id").Optional(),
		field.String("title"),
		field.String("kb").Optional(),
		field.Bool("success").Default(false),
		field.String("error").Optional(),
		field.Bool("reboot_required").Default(false),
		field.Time("installed_at").Optional().Default(time.Now),
	}
}

// Edges of the WindowsUpdateInstall.
func (WindowsUpdateInstall) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("owner", Agent.Type).Unique().Ref("windowsupdateinstalls").Required(),
	}
}
