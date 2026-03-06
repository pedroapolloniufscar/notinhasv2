package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/google/uuid"

	"notinhas/backend/internal/domain"
	"notinhas/backend/internal/messaging"
)

// fullUserRepoI combines all UserRepository methods used by UserService.
type fullUserRepoI interface {
	Create(ctx context.Context, user *domain.User) error
	FindByEmail(ctx context.Context, email string) (*domain.User, error)
	FindByWhatsApp(ctx context.Context, phone string) (*domain.User, error)
	ListByCompany(ctx context.Context, companyID uuid.UUID, statusFilter string) ([]domain.User, error)
	FindByID(ctx context.Context, id, companyID uuid.UUID) (*domain.User, error)
	UpdateStatus(ctx context.Context, id, companyID uuid.UUID, status domain.Status) error
	Delete(ctx context.Context, id, companyID uuid.UUID) error
	CountAdminsByCompany(ctx context.Context, companyID uuid.UUID) (int, error)
}

// UserService handles user management operations.
type UserService struct {
	users   fullUserRepoI
	sender  messaging.Sender
	logger  *slog.Logger
}

func NewUserService(users fullUserRepoI, sender messaging.Sender) *UserService {
	return &UserService{
		users:  users,
		sender: sender,
		logger: slog.Default(),
	}
}

// InviteUserRequest holds input for inviting a collaborator.
type InviteUserRequest struct {
	CompanyID     uuid.UUID
	Name          string
	WhatsAppPhone string
	CompanyName   string // used in welcome message
}

// InviteUserResponse holds the result of an invite operation.
type InviteUserResponse struct {
	User            domain.User
	WhatsAppSent    bool
	WhatsAppWarning string
}

// InviteUser creates a collaborator and attempts to send a WhatsApp welcome message.
// If the WhatsApp send fails, the user is still created (FR-009).
func (s *UserService) InviteUser(ctx context.Context, req InviteUserRequest) (InviteUserResponse, error) {
	if !phoneE164.MatchString(req.WhatsAppPhone) {
		return InviteUserResponse{}, domain.ErrInvalidPhone
	}

	// Global uniqueness check for WhatsApp phone
	_, err := s.users.FindByWhatsApp(ctx, req.WhatsAppPhone)
	if err == nil {
		return InviteUserResponse{}, domain.ErrPhoneAlreadyInUse
	}
	if !errors.Is(err, domain.ErrNotFound) {
		return InviteUserResponse{}, err
	}

	// Collaborators have no email/password set at invite time
	user := domain.User{
		ID:            uuid.New(),
		CompanyID:     req.CompanyID,
		Name:          req.Name,
		WhatsAppPhone: req.WhatsAppPhone,
		Role:          domain.RoleCollaborator,
		Status:        domain.StatusActive,
	}
	if err := s.users.Create(ctx, &user); err != nil {
		return InviteUserResponse{}, err
	}

	s.logger.Info("user invited", "user_id", user.ID, "company_id", req.CompanyID)

	// Attempt WhatsApp welcome — failure does NOT roll back user creation
	resp := InviteUserResponse{User: user}
	if sendErr := s.sender.SendWelcome(ctx, req.WhatsAppPhone, req.CompanyName); sendErr != nil {
		s.logger.Warn("whatsapp welcome failed", "user_id", user.ID, "error", sendErr)
		resp.WhatsAppSent = false
		resp.WhatsAppWarning = "WhatsApp message could not be sent. The user was created successfully."
	} else {
		resp.WhatsAppSent = true
	}

	return resp, nil
}

// ListUsers returns all users belonging to a company, optionally filtered by status.
func (s *UserService) ListUsers(ctx context.Context, companyID uuid.UUID, statusFilter string) ([]domain.User, error) {
	return s.users.ListByCompany(ctx, companyID, statusFilter)
}

// DeactivateUser sets a user's status to inactive.
// Rejects the operation if the user is the last active admin.
func (s *UserService) DeactivateUser(ctx context.Context, userID, companyID uuid.UUID) (*domain.User, error) {
	user, err := s.users.FindByID(ctx, userID, companyID)
	if err != nil {
		return nil, err
	}

	if user.Role == domain.RoleAdmin {
		count, err := s.users.CountAdminsByCompany(ctx, companyID)
		if err != nil {
			return nil, err
		}
		if count <= 1 {
			return nil, domain.ErrLastAdminProtection
		}
	}

	if err := s.users.UpdateStatus(ctx, userID, companyID, domain.StatusInactive); err != nil {
		return nil, err
	}
	s.logger.Info("user deactivated", "user_id", userID, "company_id", companyID)

	user.Status = domain.StatusInactive
	return user, nil
}

// ReactivateUser sets a user's status back to active.
func (s *UserService) ReactivateUser(ctx context.Context, userID, companyID uuid.UUID) (*domain.User, error) {
	user, err := s.users.FindByID(ctx, userID, companyID)
	if err != nil {
		return nil, err
	}
	if err := s.users.UpdateStatus(ctx, userID, companyID, domain.StatusActive); err != nil {
		return nil, err
	}
	s.logger.Info("user reactivated", "user_id", userID, "company_id", companyID)
	user.Status = domain.StatusActive
	return user, nil
}

// RemoveUser permanently deletes a user scoped to the company.
// Rejects the operation if the user is the last active admin.
func (s *UserService) RemoveUser(ctx context.Context, userID, companyID uuid.UUID) error {
	user, err := s.users.FindByID(ctx, userID, companyID)
	if err != nil {
		return err
	}

	if user.Role == domain.RoleAdmin {
		count, err := s.users.CountAdminsByCompany(ctx, companyID)
		if err != nil {
			return err
		}
		if count <= 1 {
			return domain.ErrLastAdminProtection
		}
	}

	if err := s.users.Delete(ctx, userID, companyID); err != nil {
		return err
	}
	s.logger.Info("user removed", "user_id", userID, "company_id", companyID)
	return nil
}

