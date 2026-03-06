package service_test

import (
	"context"
	"errors"
	"testing"

	"notinhas/backend/internal/domain"
	"notinhas/backend/internal/service"
)

// --- Mocks ---

type mockCompanyRepo struct {
	createErr error
}

func (m *mockCompanyRepo) Create(ctx context.Context, company *domain.Company) error {
	return m.createErr
}

type mockUserRepo struct {
	createErr       error
	findByEmailUser *domain.User
	findByEmailErr  error
	findByPhoneErr  error
}

func (m *mockUserRepo) Create(ctx context.Context, user *domain.User) error {
	return m.createErr
}

func (m *mockUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.findByEmailUser, m.findByEmailErr
}

func (m *mockUserRepo) FindByWhatsApp(ctx context.Context, phone string) (*domain.User, error) {
	if m.findByPhoneErr != nil {
		return nil, m.findByPhoneErr
	}
	return nil, domain.ErrNotFound
}

type mockConsentRepo struct {
	createErr error
}

func (m *mockConsentRepo) Create(ctx context.Context, consent *domain.Consent) error {
	return m.createErr
}

// --- Register tests ---

func TestAuthService_Register_Success(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{},
		"testsecret",
		8,
		"v1.0",
		"v1.0",
	)

	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
		IPAddress:     "127.0.0.1",
		UserAgent:     "test",
	}

	resp, err := svc.Register(context.Background(), req)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.Token == "" {
		t.Error("expected token to be non-empty")
	}
	if resp.User.Email == nil || *resp.User.Email != "alice@example.com" {
		t.Error("expected user email to match")
	}
}

func TestAuthService_Register_WeakPassword(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	tests := []struct {
		name     string
		password string
	}{
		{"too short", "abc1"},
		{"no digit", "abcdefgh"},
		{"no letter", "12345678"},
		{"empty", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := service.RegisterRequest{
				Name:          "Alice",
				Email:         "alice@example.com",
				Password:      tt.password,
				CompanyName:   "Acme",
				WhatsAppPhone: "+5511999999999",
				TermsAccepted: true,
			}
			_, err := svc.Register(context.Background(), req)
			if !errors.Is(err, domain.ErrWeakPassword) {
				t.Errorf("expected ErrWeakPassword, got %v", err)
			}
		})
	}
}

func TestAuthService_Register_TermsNotAccepted(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: false,
	}
	_, err := svc.Register(context.Background(), req)
	if !errors.Is(err, domain.ErrTermsNotAccepted) {
		t.Errorf("expected ErrTermsNotAccepted, got %v", err)
	}
}

func TestAuthService_Register_EmailDuplicate(t *testing.T) {
	existingUser := &domain.User{Email: strPtr("alice@example.com")}
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailUser: existingUser, findByEmailErr: nil},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
	}
	_, err := svc.Register(context.Background(), req)
	if !errors.Is(err, domain.ErrEmailAlreadyInUse) {
		t.Errorf("expected ErrEmailAlreadyInUse, got %v", err)
	}
}

func TestAuthService_Register_PhoneDuplicate(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{
			findByEmailErr: domain.ErrNotFound,
			findByPhoneErr: domain.ErrPhoneAlreadyInUse,
		},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
	}
	_, err := svc.Register(context.Background(), req)
	if !errors.Is(err, domain.ErrPhoneAlreadyInUse) {
		t.Errorf("expected ErrPhoneAlreadyInUse, got %v", err)
	}
}

func TestAuthService_Register_InvalidPhone(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "11999999999", // missing + prefix
		TermsAccepted: true,
	}
	_, err := svc.Register(context.Background(), req)
	if !errors.Is(err, domain.ErrInvalidPhone) {
		t.Errorf("expected ErrInvalidPhone, got %v", err)
	}
}

func TestAuthService_Register_InvalidCNPJ(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)
	cnpj := "12345" // invalid
	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		CompanyCNPJ:   &cnpj,
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
	}
	_, err := svc.Register(context.Background(), req)
	if !errors.Is(err, domain.ErrInvalidCNPJ) {
		t.Errorf("expected ErrInvalidCNPJ, got %v", err)
	}
}

func TestAuthService_Register_ConsentRollback(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{createErr: errors.New("db error")},
		"testsecret", 8, "v1.0", "v1.0",
	)

	req := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
	}
	_, err := svc.Register(context.Background(), req)
	if err == nil {
		t.Error("expected error when consent creation fails")
	}
}

// --- Login tests ---

func TestAuthService_Login_Success(t *testing.T) {
	// Pre-register a user, then login
	compRepo := &mockCompanyRepo{}
	userRepo := &mockUserRepo{findByEmailErr: domain.ErrNotFound}
	consentRepo := &mockConsentRepo{}

	svc := service.NewAuthService(compRepo, userRepo, consentRepo, "testsecret", 8, "v1.0", "v1.0")

	// Register first
	regReq := service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
		IPAddress:     "127.0.0.1",
		UserAgent:     "test",
	}
	regResp, err := svc.Register(context.Background(), regReq)
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}

	// Wire the created user into the mock for login lookup
	userRepo.findByEmailUser = &regResp.User
	userRepo.findByEmailErr = nil

	loginReq := service.LoginRequest{
		Email:    "alice@example.com",
		Password: "Password1",
	}
	loginResp, err := svc.Login(context.Background(), loginReq)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if loginResp.Token == "" {
		t.Error("expected non-empty token")
	}
}

func TestAuthService_Login_InvalidEmail(t *testing.T) {
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailErr: domain.ErrNotFound},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	_, err := svc.Login(context.Background(), service.LoginRequest{
		Email:    "unknown@example.com",
		Password: "Password1",
	})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_WrongPassword(t *testing.T) {
	compRepo := &mockCompanyRepo{}
	userRepo := &mockUserRepo{findByEmailErr: domain.ErrNotFound}
	svc := service.NewAuthService(compRepo, userRepo, &mockConsentRepo{}, "testsecret", 8, "v1.0", "v1.0")

	regResp, _ := svc.Register(context.Background(), service.RegisterRequest{
		Name:          "Alice",
		Email:         "alice@example.com",
		Password:      "Password1",
		CompanyName:   "Acme",
		WhatsAppPhone: "+5511999999999",
		TermsAccepted: true,
		IPAddress:     "127.0.0.1",
		UserAgent:     "test",
	})

	userRepo.findByEmailUser = &regResp.User
	userRepo.findByEmailErr = nil

	_, err := svc.Login(context.Background(), service.LoginRequest{
		Email:    "alice@example.com",
		Password: "WrongPass1",
	})
	if !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Errorf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthService_Login_InactiveUser(t *testing.T) {
	inactiveUser := &domain.User{
		Status: domain.StatusInactive,
		Email:  strPtr("alice@example.com"),
	}
	svc := service.NewAuthService(
		&mockCompanyRepo{},
		&mockUserRepo{findByEmailUser: inactiveUser},
		&mockConsentRepo{},
		"testsecret", 8, "v1.0", "v1.0",
	)

	_, err := svc.Login(context.Background(), service.LoginRequest{
		Email:    "alice@example.com",
		Password: "Password1",
	})
	if !errors.Is(err, domain.ErrAccountInactive) {
		t.Errorf("expected ErrAccountInactive, got %v", err)
	}
}

func strPtr(s string) *string { return &s }
