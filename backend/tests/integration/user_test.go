//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"notinhas/backend/internal/handler"
	appmiddleware "notinhas/backend/internal/middleware"
	"notinhas/backend/internal/messaging"
	"notinhas/backend/internal/repository"
	"notinhas/backend/internal/service"
)

// setupUserRouter builds a router with both auth and user routes for integration testing.
func setupUserRouter(t *testing.T) (http.Handler, string) {
	t.Helper()
	pool := testPool(t)

	compRepo := repository.NewCompanyRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	consentRepo := repository.NewConsentRepository(pool)

	const secret = "integration-test-secret"
	authSvc := service.NewAuthService(compRepo, userRepo, consentRepo, secret, 8, "v1.0", "v1.0")
	userSvc := service.NewUserService(userRepo, &messaging.MockSender{})

	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc)

	r := chi.NewRouter()
	r.Post("/api/v1/auth/register", authH.Register)
	r.Post("/api/v1/auth/login", authH.Login)

	r.Group(func(r chi.Router) {
		r.Use(appmiddleware.JWTAuth(secret))
		r.Use(appmiddleware.RequireAdmin)
		r.Get("/api/v1/users", userH.ListUsers)
		r.Post("/api/v1/users", userH.InviteUser)
		r.Patch("/api/v1/users/{id}", userH.UpdateUserStatus)
		r.Delete("/api/v1/users/{id}", userH.RemoveUser)
	})

	return r, secret
}

func registerAndGetToken(t *testing.T, r http.Handler, email, phone string) string {
	t.Helper()
	body := map[string]interface{}{
		"name":           "Admin",
		"email":          email,
		"password":       "Password1",
		"company_name":   "TestCo",
		"whatsapp_phone": phone,
		"terms_accepted": true,
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("register failed: %d %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	return resp["token"].(string)
}

func TestListUsers_ReturnsOnlyOwnCompany(t *testing.T) {
	r, _ := setupUserRouter(t)
	token := registerAndGetToken(t, r, "list-test@example.com", "+5511200000001")

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	users := resp["users"].([]interface{})
	if len(users) != 1 {
		t.Errorf("expected 1 user (the admin), got %d", len(users))
	}
}

func TestInviteUser_CreatesCollaborator(t *testing.T) {
	r, _ := setupUserRouter(t)
	token := registerAndGetToken(t, r, "invite-test@example.com", "+5511200000002")

	body := map[string]interface{}{
		"name":           "Collaborator",
		"whatsapp_phone": "+5511200000099",
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["whatsapp_sent"] == nil {
		t.Error("expected whatsapp_sent field in response")
	}
}

func TestPatchUser_DeactivatesUser(t *testing.T) {
	r, _ := setupUserRouter(t)
	token := registerAndGetToken(t, r, "deact-test@example.com", "+5511200000003")

	// Invite a collaborator first
	body := map[string]interface{}{
		"name":           "CollabDeact",
		"whatsapp_phone": "+5511200000098",
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var inviteResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &inviteResp)
	userID := inviteResp["user"].(map[string]interface{})["id"].(string)

	// Deactivate
	patchBody := map[string]interface{}{"status": "inactive"}
	patchPayload, _ := json.Marshal(patchBody)
	req = httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/users/%s", userID), bytes.NewReader(patchPayload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}
}

func TestDeleteUser_RemovesCollaborator(t *testing.T) {
	r, _ := setupUserRouter(t)
	token := registerAndGetToken(t, r, "del-test@example.com", "+5511200000004")

	// Invite a collaborator first
	body := map[string]interface{}{
		"name":           "ToDelete",
		"whatsapp_phone": "+5511200000097",
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(payload))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var inviteResp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &inviteResp)
	userID := inviteResp["user"].(map[string]interface{})["id"].(string)

	// Delete
	req = httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/v1/users/%s", userID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d: %s", w.Code, w.Body.String())
	}
}
