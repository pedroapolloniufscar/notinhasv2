package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notinhas/backend/internal/domain"
)

// CompanyRepository handles persistence for Company entities.
type CompanyRepository struct {
	pool *pgxpool.Pool
}

func NewCompanyRepository(pool *pgxpool.Pool) *CompanyRepository {
	return &CompanyRepository{pool: pool}
}

// Create inserts a new company and populates the ID and timestamps from the DB.
func (r *CompanyRepository) Create(ctx context.Context, company *domain.Company) error {
	query := `
		INSERT INTO companies (id, name, cnpj, currency, created_at, updated_at)
		VALUES ($1, $2, $3, $4, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		company.ID,
		company.Name,
		company.CNPJ,
		company.Currency,
	).Scan(&company.CreatedAt, &company.UpdatedAt)
}

// FindByCNPJ returns the company matching the given CNPJ, or domain.ErrNotFound.
func (r *CompanyRepository) FindByCNPJ(ctx context.Context, cnpj string) (*domain.Company, error) {
	query := `
		SELECT id, name, cnpj, currency, created_at, updated_at
		FROM companies
		WHERE cnpj = $1
		LIMIT 1
	`
	rows, err := r.pool.Query(ctx, query, cnpj)
	if err != nil {
		return nil, err
	}
	company, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.Company])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &company, err
}
