package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"notinhas/backend/internal/domain"
)

// ConsentRepository handles persistence for Consent records.
// Consents are append-only — existing records are never updated or deleted.
type ConsentRepository struct {
	pool *pgxpool.Pool
}

func NewConsentRepository(pool *pgxpool.Pool) *ConsentRepository {
	return &ConsentRepository{pool: pool}
}

// Create inserts a new consent record. The consented_at timestamp is set server-side.
func (r *ConsentRepository) Create(ctx context.Context, consent *domain.Consent) error {
	query := `
		INSERT INTO consents (id, user_id, company_id, terms_version, policy_version, consented_at, ip_address, user_agent, action)
		VALUES ($1, $2, $3, $4, $5, NOW(), $6, $7, $8)
		RETURNING consented_at
	`
	return r.pool.QueryRow(ctx, query,
		consent.ID,
		consent.UserID,
		consent.CompanyID,
		consent.TermsVersion,
		consent.PolicyVersion,
		consent.IPAddress,
		consent.UserAgent,
		consent.Action,
	).Scan(&consent.ConsentedAt)
}
