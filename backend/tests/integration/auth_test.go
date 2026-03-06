//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"notinhas/backend/internal/handler"
	"notinhas/backend/internal/repository"
	"notinhas/backend/internal/service"
)

// setupRouter initialises a real (in-memory or test-db) router for integration tests.
// Requires TEST_DATABASE_URL environment variable to be set.
func setupRouter(t *testing.T) http.Handler {
	t.Helper()
	pool := testPool(t) // defined in helpers_test.go

	compRepo := repository.NewCompanyRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	consentRepo := repository.NewConsentRepository(pool)

	const secret = "integration-test-secret"
	svc := service.NewAuthService(compRepo, userRepo, consentRepo, secret, 8, "v1.0", "v1.0")
	h := handler.NewAuthHandler(svc)

	r := chi.NewRouter()
	r.Post("/api/v1/auth/register", h.Register)
	r.Post("/api/v1/auth/login", h.Login)
	r.Post("/api/v1/auth/logout", h.Logout)
	return r
}

func TestRegister_HappyPath(t *testing.T) {
	r := setupRouter(t)

	body := map[string]interface{}{
		"name":           "Alice",
		"email":          "alice@example.com",
		"password":       "Password1",
		"company_name":   "Acme",
		"whatsapp_phone": "+5511999999999",
		"terms_accepted": true,
	}
	payload, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp["token"] == "" || resp["token"] == nil {
		t.Error("expected non-empty token in response")
	}
}

func TestRegister_MissingRequiredFields(t *testing.T) {
	r := setupRouter(t)

	body := map[string]interface{}{
		"email": "nopw@example.com",
		// missing name, password, company_name, whatsapp_phone, terms_accepted
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnprocessableEntity && w.Code != http.StatusBadRequest {
		t.Fatalf("expected 422 or 400, got %d", w.Code)
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	r := setupRouter(t)

	body := map[string]interface{}{
		"name":           "Alice",
		"email":          "dup@example.com",
		"password":       "Password1",
		"company_name":   "Acme",
		"whatsapp_phone": "+5511888888888",
		"terms_accepted": true,
	}
	payload, _ := json.Marshal(body)

	// First registration
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("first registration failed: %d %s", w.Code, w.Body.String())
	}

	// Second with same email
	body["whatsapp_phone"] = "+5511777777777"
	payload, _ = json.Marshal(body)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}
}

func TestRegister_JWTValidFormat(t *testing.T) {
	r := setupRouter(t)

	body := map[string]interface{}{
		"name":           "Bob",
		"email":          "bob@example.com",
		"password":       "Password1",
		"company_name":   "BobCo",
		"whatsapp_phone": "+5511666666666",
		"terms_accepted": true,
	}
	payload, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var resp map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &resp)
	token, ok := resp["token"].(string)
	if !ok || token == "" {
		t.Fatal("token not present or empty")
	}
	// JWT has 3 dot-separated parts
	parts := 0
	for _, c := range token {
		if c == '.' {
			parts++
		}
	}
	if parts != 2 {
		t.Errorf("expected JWT with 2 dots, got token: %s", token)
	}
}
