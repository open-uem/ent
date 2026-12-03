package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// Authentication holds the schema definition for the Authentication entity.
type Authentication struct {
	ent.Schema
}

// Fields of the Authentication.
func (Authentication) Fields() []ent.Field {
	return []ent.Field{
		field.Bool("use_certificates").Optional().Default(true),
		field.Bool("allow_register").Optional().Default(false),
		field.Bool("use_OIDC").Optional().Default(false),
		field.String("OIDC_provider").Optional().Default(""),
		field.String("OIDC_issuer_url").Optional().Default(""),
		field.String("OIDC_client_id").Optional().Default(""),
		field.String("OIDC_role").Optional().Default(""),
		field.String("OIDC_cookie_encription_key").Optional().Default(""),
		field.Bool("OIDC_auto_create_account").Optional().Default(true),
		field.Bool("OIDC_auto_approve").Optional().Default(true),
		field.Bool("use_passwd").Optional().Default(true),
		field.String("ldap_server").Optional().Default(""),
		field.Int("ldap_port").Optional().Default(389),
		field.Bool("ldap_use_tls").Optional().Default(false),
		field.Bool("ldap_skip_verify").Optional().Default(false),
		field.String("ldap_bind_dn").Optional().Default(""),
		field.String("ldap_bind_password").Optional().Default(""),
		field.String("ldap_base_dn").Optional().Default(""),
		field.String("ldap_user_filter").Optional().Default(""),
	}
}
