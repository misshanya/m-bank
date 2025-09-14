package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Unique(),

		field.String("username").
			Unique().
			NotEmpty().
			MaxLen(32),

		field.String("full_name").
			MaxLen(32),

		field.String("password").
			Sensitive().
			NotEmpty(),

		field.Int64("balance").
			Default(10000),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("sent_transactions", Transaction.Type).
			Ref("from_user"),

		edge.From("received_transactions", Transaction.Type).
			Ref("to_user"),
	}
}
