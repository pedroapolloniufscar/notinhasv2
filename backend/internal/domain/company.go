package domain

import (
	"time"

	"github.com/google/uuid"
)

type Company struct {
	ID        uuid.UUID  `db:"id"`
	Name      string     `db:"name"`
	CNPJ      *string    `db:"cnpj"`
	Currency  string     `db:"currency"`
	CreatedAt time.Time  `db:"created_at"`
	UpdatedAt time.Time  `db:"updated_at"`
}
