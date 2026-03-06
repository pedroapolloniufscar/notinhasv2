package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"notinhas/backend/internal/domain"
)

// UserRepository handles persistence for User entities.
type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

// Create inserts a new user and populates timestamps from DB.
func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (id, company_id, name, email, password_hash, whatsapp_phone, role, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		RETURNING created_at, updated_at
	`
	return r.pool.QueryRow(ctx, query,
		user.ID,
		user.CompanyID,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.WhatsAppPhone,
		user.Role,
		user.Status,
	).Scan(&user.CreatedAt, &user.UpdatedAt)
}

// FindByEmail returns the user with the given email, or domain.ErrNotFound.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, company_id, name, email, password_hash, whatsapp_phone, role, status, created_at, updated_at
		FROM users
		WHERE email = $1
		LIMIT 1
	`
	rows, err := r.pool.Query(ctx, query, email)
	if err != nil {
		return nil, err
	}
	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

// FindByWhatsApp returns the user with the given WhatsApp phone, or domain.ErrNotFound.
// The search is global (not scoped to a company) as phones are globally unique.
func (r *UserRepository) FindByWhatsApp(ctx context.Context, phone string) (*domain.User, error) {
	query := `
		SELECT id, company_id, name, email, password_hash, whatsapp_phone, role, status, created_at, updated_at
		FROM users
		WHERE whatsapp_phone = $1
		LIMIT 1
	`
	rows, err := r.pool.Query(ctx, query, phone)
	if err != nil {
		return nil, err
	}
	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

// ListByCompany returns all users belonging to a company, optionally filtered by status.
// statusFilter can be "active", "inactive", or "" for all.
func (r *UserRepository) ListByCompany(ctx context.Context, companyID uuid.UUID, statusFilter string) ([]domain.User, error) {
	var rows pgx.Rows
	var err error

	if statusFilter != "" {
		rows, err = r.pool.Query(ctx, `
			SELECT id, company_id, name, email, password_hash, whatsapp_phone, role, status, created_at, updated_at
			FROM users
			WHERE company_id = $1 AND status = $2
			ORDER BY created_at DESC
		`, companyID, statusFilter)
	} else {
		rows, err = r.pool.Query(ctx, `
			SELECT id, company_id, name, email, password_hash, whatsapp_phone, role, status, created_at, updated_at
			FROM users
			WHERE company_id = $1
			ORDER BY created_at DESC
		`, companyID)
	}
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[domain.User])
}

// FindByID returns a user scoped to the given company, or domain.ErrNotFound.
func (r *UserRepository) FindByID(ctx context.Context, id, companyID uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, company_id, name, email, password_hash, whatsapp_phone, role, status, created_at, updated_at
		FROM users
		WHERE id = $1 AND company_id = $2
		LIMIT 1
	`
	rows, err := r.pool.Query(ctx, query, id, companyID)
	if err != nil {
		return nil, err
	}
	user, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[domain.User])
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	return &user, err
}

// UpdateStatus sets the status of a user scoped to the company.
func (r *UserRepository) UpdateStatus(ctx context.Context, id, companyID uuid.UUID, status domain.Status) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE users SET status = $1, updated_at = NOW()
		WHERE id = $2 AND company_id = $3
	`, status, id, companyID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// Delete removes a user scoped to the company.
func (r *UserRepository) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `
		DELETE FROM users WHERE id = $1 AND company_id = $2
	`, id, companyID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// CountAdminsByCompany returns the number of active admins in a company.
func (r *UserRepository) CountAdminsByCompany(ctx context.Context, companyID uuid.UUID) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM users
		WHERE company_id = $1 AND role = 'admin' AND status = 'active'
	`, companyID).Scan(&count)
	return count, err
}
