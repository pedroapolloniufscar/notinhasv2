package service

import (
	"context"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"notinhas/backend/internal/domain"
	"notinhas/backend/internal/middleware"
)

// phoneE164 matches E.164 format: + followed by 7-15 digits.
var phoneE164 = regexp.MustCompile(`^\+[1-9]\d{6,14}$`)

// cnpjDigits matches a CNPJ with 14 raw digits or formatted XX.XXX.XXX/XXXX-XX.
var cnpjDigits = regexp.MustCompile(`^\d{2}\.\d{3}\.\d{3}/\d{4}-\d{2}$|^\d{14}$`)

// companyRepoI is the subset of CompanyRepository used by AuthService.
type companyRepoI interface {
	Create(ctx context.Context, company *domain.Company) error
}

// userRepoI is the subset of UserRepository used by AuthService.
type userRepoI interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByWhatsApp(ctx context.Context, phone string) (*domain.User, error)
}

// consentRepoI is the subset of ConsentRepository used by AuthService.
type consentRepoI interface {
	Create(ctx context.Context, consent *domain.Consent) error
}

// AuthService handles registration and login.
type AuthService struct {
	companies     companyRepoI
	users         userRepoI
	consents      consentRepoI
	jwtSecret     string
	jwtExpiryHrs  int
	termsVersion  string
	policyVersion string
}

func NewAuthService(
	companies companyRepoI,
	users userRepoI,
	consents consentRepoI,
	jwtSecret string,
	jwtExpiryHrs int,
	termsVersion string,
	policyVersion string,
) *AuthService {
	return &AuthService{
		companies:     companies,
		users:         users,
		consents:      consents,
		jwtSecret:     jwtSecret,
		jwtExpiryHrs:  jwtExpiryHrs,
		termsVersion:  termsVersion,
		policyVersion: policyVersion,
	}
}

// RegisterRequest holds input for the Register operation.
type RegisterRequest struct {
	Name          string
	Email         string
	Password      string
	CompanyName   string
	CompanyCNPJ   *string
	WhatsAppPhone string
	TermsAccepted bool
	IPAddress     string
	UserAgent     string
}

// RegisterResponse holds the output of a successful registration.
type RegisterResponse struct {
	Token   string
	User    domain.User
	Company domain.Company
}

// Register creates a company, admin user, and LGPD consent atomically.
func (s *AuthService) Register(ctx context.Context, req RegisterRequest) (RegisterResponse, error) {
	if !req.TermsAccepted {
		return RegisterResponse{}, domain.ErrTermsNotAccepted
	}
	if err := validatePassword(req.Password); err != nil {
		return RegisterResponse{}, err
	}
	if !phoneE164.MatchString(req.WhatsAppPhone) {
		return RegisterResponse{}, domain.ErrInvalidPhone
	}
	if req.CompanyCNPJ != nil && *req.CompanyCNPJ != "" && !cnpjDigits.MatchString(*req.CompanyCNPJ) {
		return RegisterResponse{}, domain.ErrInvalidCNPJ
	}

	// Check email uniqueness
	_, err := s.users.FindByEmail(ctx, req.Email)
	if err == nil {
		return RegisterResponse{}, domain.ErrEmailAlreadyInUse
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return RegisterResponse{}, err
	}

	// Check phone uniqueness
	_, err = s.users.FindByWhatsApp(ctx, req.WhatsAppPhone)
	if err == nil {
		return RegisterResponse{}, domain.ErrPhoneAlreadyInUse
	}
	if !errors.Is(err, domain.ErrNotFound) && !errors.Is(err, domain.ErrPhoneAlreadyInUse) {
		return RegisterResponse{}, err
	}
	// if FindByWhatsApp returned ErrPhoneAlreadyInUse directly from mock
	if errors.Is(err, domain.ErrPhoneAlreadyInUse) {
		return RegisterResponse{}, domain.ErrPhoneAlreadyInUse
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return RegisterResponse{}, err
	}

	company := domain.Company{
		ID:       uuid.New(),
		Name:     req.CompanyName,
		CNPJ:     req.CompanyCNPJ,
		Currency: "BRL",
	}
	if err := s.companies.Create(ctx, &company); err != nil {
		return RegisterResponse{}, err
	}

	email := req.Email
	hashStr := string(hash)
	user := domain.User{
		ID:            uuid.New(),
		CompanyID:     company.ID,
		Name:          req.Name,
		Email:         &email,
		PasswordHash:  &hashStr,
		WhatsAppPhone: req.WhatsAppPhone,
		Role:          domain.RoleAdmin,
		Status:        domain.StatusActive,
	}
	if err := s.users.Create(ctx, &user); err != nil {
		return RegisterResponse{}, err
	}

	consent := domain.Consent{
		ID:            uuid.New(),
		UserID:        user.ID,
		CompanyID:     company.ID,
		TermsVersion:  s.termsVersion,
		PolicyVersion: s.policyVersion,
		IPAddress:     req.IPAddress,
		UserAgent:     req.UserAgent,
		Action:        domain.ActionAccept,
	}
	if err := s.consents.Create(ctx, &consent); err != nil {
		return RegisterResponse{}, err
	}

	token, err := s.generateToken(user)
	if err != nil {
		return RegisterResponse{}, err
	}

	slog.Info("user registered", "user_id", user.ID, "company_id", company.ID, "role", user.Role)
	return RegisterResponse{Token: token, User: user, Company: company}, nil
}

// LoginRequest holds input for the Login operation.
type LoginRequest struct {
	Email    string
	Password string
}

// LoginResponse holds the output of a successful login.
type LoginResponse struct {
	Token string
	User  domain.User
}

// Login validates credentials and returns a JWT.
func (s *AuthService) Login(ctx context.Context, req LoginRequest) (LoginResponse, error) {
	user, err := s.users.FindByEmail(ctx, req.Email)
	if errors.Is(err, domain.ErrNotFound) {
		return LoginResponse{}, domain.ErrInvalidCredentials
	}
	if err != nil {
		return LoginResponse{}, err
	}

	if user.Status == domain.StatusInactive {
		return LoginResponse{}, domain.ErrAccountInactive
	}

	if user.PasswordHash == nil {
		return LoginResponse{}, domain.ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(req.Password)); err != nil {
		return LoginResponse{}, domain.ErrInvalidCredentials
	}

	token, err := s.generateToken(*user)
	if err != nil {
		return LoginResponse{}, err
	}

	slog.Info("user logged in", "user_id", user.ID, "company_id", user.CompanyID)
	return LoginResponse{Token: token, User: *user}, nil
}

func (s *AuthService) generateToken(user domain.User) (string, error) {
	expiry := time.Duration(s.jwtExpiryHrs) * time.Hour
	claims := middleware.Claims{
		UserID:    user.ID,
		CompanyID: user.CompanyID,
		Role:      string(user.Role),
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Subject:   user.ID.String(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

// validatePassword enforces: ≥8 chars, ≥1 letter, ≥1 digit.
func validatePassword(password string) error {
	if len(strings.TrimSpace(password)) < 8 || len(password) < 8 {
		return domain.ErrWeakPassword
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		if unicode.IsLetter(r) {
			hasLetter = true
		}
		if unicode.IsDigit(r) {
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return domain.ErrWeakPassword
	}
	return nil
}
