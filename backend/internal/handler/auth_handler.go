package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"notinhas/backend/internal/domain"
	"notinhas/backend/internal/service"
)

// AuthHandler handles authentication HTTP endpoints.
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type registerRequest struct {
	Name          string  `json:"name"`
	Email         string  `json:"email"`
	Password      string  `json:"password"`
	CompanyName   string  `json:"company_name"`
	CompanyCNPJ   *string `json:"company_cnpj,omitempty"`
	WhatsAppPhone string  `json:"whatsapp_phone"`
	TermsAccepted bool    `json:"terms_accepted"`
}

type registerResponse struct {
	Token   string      `json:"token"`
	User    userPayload `json:"user"`
	Company compPayload `json:"company"`
}

type userPayload struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Email         *string `json:"email,omitempty"`
	WhatsAppPhone string  `json:"whatsapp_phone"`
	Role          string  `json:"role"`
	Status        string  `json:"status"`
}

type compPayload struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	CNPJ     *string `json:"cnpj,omitempty"`
	Currency string  `json:"currency"`
}

// Register handles POST /api/v1/auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON", nil)
		return
	}

	// Validate required fields
	fields := map[string]string{}
	if req.Name == "" {
		fields["name"] = "required"
	}
	if req.Email == "" {
		fields["email"] = "required"
	}
	if req.Password == "" {
		fields["password"] = "required"
	}
	if req.CompanyName == "" {
		fields["company_name"] = "required"
	}
	if req.WhatsAppPhone == "" {
		fields["whatsapp_phone"] = "required"
	}
	if !req.TermsAccepted {
		fields["terms_accepted"] = "must be true"
	}
	if len(fields) > 0 {
		RespondError(w, http.StatusUnprocessableEntity, "validation failed", fields)
		return
	}

	svcReq := service.RegisterRequest{
		Name:          req.Name,
		Email:         req.Email,
		Password:      req.Password,
		CompanyName:   req.CompanyName,
		CompanyCNPJ:   req.CompanyCNPJ,
		WhatsAppPhone: req.WhatsAppPhone,
		TermsAccepted: req.TermsAccepted,
		IPAddress:     r.RemoteAddr,
		UserAgent:     r.UserAgent(),
	}

	resp, err := h.svc.Register(r.Context(), svcReq)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrTermsNotAccepted):
			RespondError(w, http.StatusUnprocessableEntity, err.Error(), map[string]string{"terms_accepted": "must be true"})
		case errors.Is(err, domain.ErrWeakPassword):
			RespondError(w, http.StatusUnprocessableEntity, err.Error(), map[string]string{"password": err.Error()})
		case errors.Is(err, domain.ErrInvalidPhone):
			RespondError(w, http.StatusUnprocessableEntity, err.Error(), map[string]string{"whatsapp_phone": err.Error()})
		case errors.Is(err, domain.ErrInvalidCNPJ):
			RespondError(w, http.StatusUnprocessableEntity, err.Error(), map[string]string{"company_cnpj": err.Error()})
		case errors.Is(err, domain.ErrEmailAlreadyInUse):
			RespondError(w, http.StatusConflict, err.Error(), map[string]string{"email": "already in use"})
		case errors.Is(err, domain.ErrPhoneAlreadyInUse):
			RespondError(w, http.StatusConflict, err.Error(), map[string]string{"whatsapp_phone": "already in use"})
		default:
			RespondError(w, http.StatusInternalServerError, "internal error", nil)
		}
		return
	}

	RespondJSON(w, http.StatusCreated, registerResponse{
		Token: resp.Token,
		User: userPayload{
			ID:            resp.User.ID.String(),
			Name:          resp.User.Name,
			Email:         resp.User.Email,
			WhatsAppPhone: resp.User.WhatsAppPhone,
			Role:          string(resp.User.Role),
			Status:        string(resp.User.Status),
		},
		Company: compPayload{
			ID:       resp.Company.ID.String(),
			Name:     resp.Company.Name,
			CNPJ:     resp.Company.CNPJ,
			Currency: resp.Company.Currency,
		},
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token string      `json:"token"`
	User  userPayload `json:"user"`
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON", nil)
		return
	}

	resp, err := h.svc.Login(r.Context(), service.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidCredentials):
			RespondError(w, http.StatusUnauthorized, "invalid credentials", nil)
		case errors.Is(err, domain.ErrAccountInactive):
			RespondError(w, http.StatusForbidden, err.Error(), nil)
		default:
			RespondError(w, http.StatusInternalServerError, "internal error", nil)
		}
		return
	}

	RespondJSON(w, http.StatusOK, loginResponse{
		Token: resp.Token,
		User: userPayload{
			ID:            resp.User.ID.String(),
			Name:          resp.User.Name,
			Email:         resp.User.Email,
			WhatsAppPhone: resp.User.WhatsAppPhone,
			Role:          string(resp.User.Role),
			Status:        string(resp.User.Status),
		},
	})
}

// Logout handles POST /api/v1/auth/logout.
// In Phase 1 this is client-side only (discard token). Returns 204.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
