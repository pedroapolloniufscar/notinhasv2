package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"notinhas/backend/internal/domain"
	"notinhas/backend/internal/service"
)

// --- Mocks for UserService ---

type mockFullUserRepo struct {
	users              []domain.User
	createErr          error
	findByPhoneUser    *domain.User
	findByPhoneErr     error
	updateStatusErr    error
	deleteErr          error
	activeAdminCount   int
	countErr           error
}

func (m *mockFullUserRepo) Create(ctx context.Context, user *domain.User) error {
	if m.createErr != nil {
		return m.createErr
	}
	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	m.users = append(m.users, *user)
	return nil
}

func (m *mockFullUserRepo) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return nil, domain.ErrNotFound
}

func (m *mockFullUserRepo) FindByWhatsApp(ctx context.Context, phone string) (*domain.User, error) {
	if m.findByPhoneUser != nil {
		return m.findByPhoneUser, m.findByPhoneErr
	}
	if m.findByPhoneErr != nil {
		return nil, m.findByPhoneErr
	}
	return nil, domain.ErrNotFound
}

func (m *mockFullUserRepo) ListByCompany(ctx context.Context, companyID uuid.UUID, statusFilter string) ([]domain.User, error) {
	var result []domain.User
	for _, u := range m.users {
		if u.CompanyID == companyID {
			if statusFilter == "" || string(u.Status) == statusFilter {
				result = append(result, u)
			}
		}
	}
	return result, nil
}

func (m *mockFullUserRepo) FindByID(ctx context.Context, id, companyID uuid.UUID) (*domain.User, error) {
	for _, u := range m.users {
		if u.ID == id && u.CompanyID == companyID {
			return &u, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockFullUserRepo) UpdateStatus(ctx context.Context, id, companyID uuid.UUID, status domain.Status) error {
	if m.updateStatusErr != nil {
		return m.updateStatusErr
	}
	for i, u := range m.users {
		if u.ID == id && u.CompanyID == companyID {
			m.users[i].Status = status
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockFullUserRepo) Delete(ctx context.Context, id, companyID uuid.UUID) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, u := range m.users {
		if u.ID == id && u.CompanyID == companyID {
			m.users = append(m.users[:i], m.users[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockFullUserRepo) CountAdminsByCompany(ctx context.Context, companyID uuid.UUID) (int, error) {
	if m.countErr != nil {
		return 0, m.countErr
	}
	return m.activeAdminCount, nil
}

type mockSender struct {
	sendErr error
	called  bool
}

func (m *mockSender) SendWelcome(ctx context.Context, toPhone, companyName string) error {
	m.called = true
	return m.sendErr
}

// --- InviteUser tests ---

func TestUserService_InviteUser_Success(t *testing.T) {
	repo := &mockFullUserRepo{}
	sender := &mockSender{}
	svc := service.NewUserService(repo, sender)

	companyID := uuid.New()
	resp, err := svc.InviteUser(context.Background(), service.InviteUserRequest{
		CompanyID:     companyID,
		Name:          "Bob",
		WhatsAppPhone: "+5511999999999",
		CompanyName:   "Acme",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if resp.User.ID == uuid.Nil {
		t.Error("expected user to have an ID")
	}
	if !sender.called {
		t.Error("expected SendWelcome to be called")
	}
	if !resp.WhatsAppSent {
		t.Error("expected WhatsAppSent to be true")
	}
}

func TestUserService_InviteUser_PhoneDuplicate(t *testing.T) {
	existing := &domain.User{WhatsAppPhone: "+5511999999999"}
	repo := &mockFullUserRepo{findByPhoneUser: existing}
	svc := service.NewUserService(repo, &mockSender{})

	_, err := svc.InviteUser(context.Background(), service.InviteUserRequest{
		CompanyID:     uuid.New(),
		Name:          "Bob",
		WhatsAppPhone: "+5511999999999",
	})
	if !errors.Is(err, domain.ErrPhoneAlreadyInUse) {
		t.Errorf("expected ErrPhoneAlreadyInUse, got %v", err)
	}
}

func TestUserService_InviteUser_WhatsAppFailure_UserStillCreated(t *testing.T) {
	repo := &mockFullUserRepo{}
	sender := &mockSender{sendErr: errors.New("network timeout")}
	svc := service.NewUserService(repo, sender)

	resp, err := svc.InviteUser(context.Background(), service.InviteUserRequest{
		CompanyID:     uuid.New(),
		Name:          "Carol",
		WhatsAppPhone: "+5511888888888",
		CompanyName:   "Acme",
	})

	if err != nil {
		t.Fatalf("expected no error despite WhatsApp failure, got %v", err)
	}
	if resp.User.ID == uuid.Nil {
		t.Error("user should have been created even when WhatsApp fails")
	}
	if resp.WhatsAppSent {
		t.Error("WhatsAppSent should be false when send fails")
	}
	if resp.WhatsAppWarning == "" {
		t.Error("WhatsAppWarning should be non-empty when send fails")
	}
}

func TestUserService_Deactivate_Success(t *testing.T) {
	companyID := uuid.New()
	userID := uuid.New()
	repo := &mockFullUserRepo{
		users: []domain.User{
			{ID: userID, CompanyID: companyID, Role: domain.RoleCollaborator, Status: domain.StatusActive},
		},
		activeAdminCount: 1,
	}
	svc := service.NewUserService(repo, &mockSender{})

	user, err := svc.DeactivateUser(context.Background(), userID, companyID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Status != domain.StatusInactive {
		t.Error("expected user to be inactive")
	}
}

func TestUserService_Deactivate_LastAdminProtection(t *testing.T) {
	companyID := uuid.New()
	adminID := uuid.New()
	repo := &mockFullUserRepo{
		users: []domain.User{
			{ID: adminID, CompanyID: companyID, Role: domain.RoleAdmin, Status: domain.StatusActive},
		},
		activeAdminCount: 1,
	}
	svc := service.NewUserService(repo, &mockSender{})

	_, err := svc.DeactivateUser(context.Background(), adminID, companyID)
	if !errors.Is(err, domain.ErrLastAdminProtection) {
		t.Errorf("expected ErrLastAdminProtection, got %v", err)
	}
}

func TestUserService_Remove_LastAdminProtection(t *testing.T) {
	companyID := uuid.New()
	adminID := uuid.New()
	repo := &mockFullUserRepo{
		users: []domain.User{
			{ID: adminID, CompanyID: companyID, Role: domain.RoleAdmin, Status: domain.StatusActive},
		},
		activeAdminCount: 1,
	}
	svc := service.NewUserService(repo, &mockSender{})

	err := svc.RemoveUser(context.Background(), adminID, companyID)
	if !errors.Is(err, domain.ErrLastAdminProtection) {
		t.Errorf("expected ErrLastAdminProtection, got %v", err)
	}
}

func TestUserService_Reactivate_Success(t *testing.T) {
	companyID := uuid.New()
	userID := uuid.New()
	repo := &mockFullUserRepo{
		users: []domain.User{
			{ID: userID, CompanyID: companyID, Status: domain.StatusInactive},
		},
	}
	svc := service.NewUserService(repo, &mockSender{})

	user, err := svc.ReactivateUser(context.Background(), userID, companyID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if user.Status != domain.StatusActive {
		t.Error("expected user to be active")
	}
}

func TestUserService_Remove_Success(t *testing.T) {
	companyID := uuid.New()
	userID := uuid.New()
	repo := &mockFullUserRepo{
		users: []domain.User{
			{ID: userID, CompanyID: companyID, Role: domain.RoleCollaborator, Status: domain.StatusActive},
		},
		activeAdminCount: 1,
	}
	svc := service.NewUserService(repo, &mockSender{})

	err := svc.RemoveUser(context.Background(), userID, companyID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(repo.users) != 0 {
		t.Error("expected user to be deleted from repo")
	}
}
