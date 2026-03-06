package domain

import (
	"time"

	"github.com/google/uuid"
)

type Role string
type Status string

const (
	RoleAdmin        Role   = "admin"
	RoleCollaborator Role   = "collaborator"
	StatusActive     Status = "active"
	StatusInactive   Status = "inactive"
)

type User struct {
	ID            uuid.UUID `db:"id"`
	CompanyID     uuid.UUID `db:"company_id"`
	Name          string    `db:"name"`
	Email         *string   `db:"email"`
	PasswordHash  *string   `db:"password_hash"`
	WhatsAppPhone string    `db:"whatsapp_phone"`
	Role          Role      `db:"role"`
	Status        Status    `db:"status"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}
