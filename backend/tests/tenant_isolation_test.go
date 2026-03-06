//go:build integration

package tests_test

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"notinhas/backend/internal/domain"
	"notinhas/backend/internal/repository"
	"notinhas/backend/internal/service"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration test")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to create pool: %v", err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// TestTenantIsolation_UsersNotCrossVisible verifies that users from company A
// are invisible when querying with company B's ID.
func TestTenantIsolation_UsersNotCrossVisible(t *testing.T) {
	pool := testPool(t)

	compRepo := repository.NewCompanyRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	consentRepo := repository.NewConsentRepository(pool)

	const secret = "isolation-test-secret"
	svc := service.NewAuthService(compRepo, userRepo, consentRepo, secret, 8, "v1.0", "v1.0")
	ctx := context.Background()

	// Register company A
	respA, err := svc.Register(ctx, service.RegisterRequest{
		Name:          "AdminA",
		Email:         "admin-a@tenant-isolation.test",
		Password:      "Password1",
		CompanyName:   "Company A",
		WhatsAppPhone: "+5511901010101",
		TermsAccepted: true,
		IPAddress:     "127.0.0.1",
		UserAgent:     "test",
	})
	if err != nil {
		t.Fatalf("register company A failed: %v", err)
	}

	// Register company B
	respB, err := svc.Register(ctx, service.RegisterRequest{
		Name:          "AdminB",
		Email:         "admin-b@tenant-isolation.test",
		Password:      "Password1",
		CompanyName:   "Company B",
		WhatsAppPhone: "+5511902020202",
		TermsAccepted: true,
		IPAddress:     "127.0.0.1",
		UserAgent:     "test",
	})
	if err != nil {
		t.Fatalf("register company B failed: %v", err)
	}

	// Verify admin A is not visible under company B's scope
	usersForB, err := userRepo.ListByCompany(ctx, respB.User.CompanyID, "")
	if err != nil {
		t.Fatalf("ListByCompany for B failed: %v", err)
	}
	for _, u := range usersForB {
		if u.CompanyID == respA.User.CompanyID {
			t.Errorf("company A user leaked into company B listing: user %s", u.ID)
		}
	}

	// Verify admin B is not visible under company A's scope
	usersForA, err := userRepo.ListByCompany(ctx, respA.User.CompanyID, "")
	if err != nil {
		t.Fatalf("ListByCompany for A failed: %v", err)
	}
	for _, u := range usersForA {
		if u.CompanyID == respB.User.CompanyID {
			t.Errorf("company B user leaked into company A listing: user %s", u.ID)
		}
	}

	// Each company should have exactly 1 user (the admin)
	if len(usersForA) != 1 {
		t.Errorf("expected 1 user for company A, got %d", len(usersForA))
	}
	if len(usersForB) != 1 {
		t.Errorf("expected 1 user for company B, got %d", len(usersForB))
	}

	// Ensure domain types have correct company IDs
	if usersForA[0].CompanyID != respA.User.CompanyID {
		t.Error("user A has wrong company ID")
	}
	if usersForB[0].CompanyID != respB.User.CompanyID {
		t.Error("user B has wrong company ID")
	}
	_ = domain.StatusActive // ensure domain package is used
}
