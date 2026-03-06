package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"notinhas/backend/internal/domain"
	appmiddleware "notinhas/backend/internal/middleware"
	"notinhas/backend/internal/service"
)

// UserHandler handles user management HTTP endpoints.
type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type userResponse struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Email         *string `json:"email,omitempty"`
	WhatsAppPhone string  `json:"whatsapp_phone"`
	Role          string  `json:"role"`
	Status        string  `json:"status"`
}

func toUserResponse(u domain.User) userResponse {
	return userResponse{
		ID:            u.ID.String(),
		Name:          u.Name,
		Email:         u.Email,
		WhatsAppPhone: u.WhatsAppPhone,
		Role:          string(u.Role),
		Status:        string(u.Status),
	}
}

// ListUsers handles GET /api/v1/users.
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	companyID := appmiddleware.TenantID(r)
	statusFilter := r.URL.Query().Get("status")

	users, err := h.svc.ListUsers(r.Context(), companyID, statusFilter)
	if err != nil {
		RespondError(w, http.StatusInternalServerError, "internal error", nil)
		return
	}

	result := make([]userResponse, len(users))
	for i, u := range users {
		result[i] = toUserResponse(u)
	}
	RespondJSON(w, http.StatusOK, map[string]any{"users": result})
}

type inviteRequest struct {
	Name          string `json:"name"`
	WhatsAppPhone string `json:"whatsapp_phone"`
}

type inviteResponse struct {
	User            userResponse `json:"user"`
	WhatsAppSent    bool         `json:"whatsapp_sent"`
	WhatsAppWarning string       `json:"whatsapp_warning,omitempty"`
}

// InviteUser handles POST /api/v1/users.
func (h *UserHandler) InviteUser(w http.ResponseWriter, r *http.Request) {
	companyID := appmiddleware.TenantID(r)

	var req inviteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON", nil)
		return
	}

	fields := map[string]string{}
	if req.Name == "" {
		fields["name"] = "required"
	}
	if req.WhatsAppPhone == "" {
		fields["whatsapp_phone"] = "required"
	}
	if len(fields) > 0 {
		RespondError(w, http.StatusUnprocessableEntity, "validation failed", fields)
		return
	}

	resp, err := h.svc.InviteUser(r.Context(), service.InviteUserRequest{
		CompanyID:     companyID,
		Name:          req.Name,
		WhatsAppPhone: req.WhatsAppPhone,
		CompanyName:   "", // populated from company lookup in future; mock ignores it
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrPhoneAlreadyInUse):
			RespondError(w, http.StatusConflict, err.Error(), map[string]string{"whatsapp_phone": "already in use"})
		case errors.Is(err, domain.ErrInvalidPhone):
			RespondError(w, http.StatusUnprocessableEntity, err.Error(), map[string]string{"whatsapp_phone": err.Error()})
		default:
			RespondError(w, http.StatusInternalServerError, "internal error", nil)
		}
		return
	}

	RespondJSON(w, http.StatusCreated, inviteResponse{
		User:            toUserResponse(resp.User),
		WhatsAppSent:    resp.WhatsAppSent,
		WhatsAppWarning: resp.WhatsAppWarning,
	})
}

type updateStatusRequest struct {
	Status string `json:"status"`
}

// UpdateUserStatus handles PATCH /api/v1/users/{id}.
func (h *UserHandler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	companyID := appmiddleware.TenantID(r)

	rawID := chi.URLParam(r, "id")
	userID, err := uuid.Parse(rawID)
	if err != nil {
		RespondError(w, http.StatusNotFound, "not found", nil)
		return
	}

	var req updateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondError(w, http.StatusBadRequest, "invalid JSON", nil)
		return
	}

	var user *domain.User
	switch req.Status {
	case "inactive":
		user, err = h.svc.DeactivateUser(r.Context(), userID, companyID)
	case "active":
		user, err = h.svc.ReactivateUser(r.Context(), userID, companyID)
	default:
		RespondError(w, http.StatusUnprocessableEntity, "status must be 'active' or 'inactive'", nil)
		return
	}

	if err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			RespondError(w, http.StatusNotFound, "not found", nil)
		case errors.Is(err, domain.ErrLastAdminProtection):
			RespondError(w, http.StatusConflict, err.Error(), nil)
		default:
			RespondError(w, http.StatusInternalServerError, "internal error", nil)
		}
		return
	}

	RespondJSON(w, http.StatusOK, toUserResponse(*user))
}

// RemoveUser handles DELETE /api/v1/users/{id}.
func (h *UserHandler) RemoveUser(w http.ResponseWriter, r *http.Request) {
	companyID := appmiddleware.TenantID(r)

	rawID := chi.URLParam(r, "id")
	userID, err := uuid.Parse(rawID)
	if err != nil {
		// 404 — never reveal other tenants via 403
		RespondError(w, http.StatusNotFound, "not found", nil)
		return
	}

	if err := h.svc.RemoveUser(r.Context(), userID, companyID); err != nil {
		switch {
		case errors.Is(err, domain.ErrNotFound):
			RespondError(w, http.StatusNotFound, "not found", nil)
		case errors.Is(err, domain.ErrLastAdminProtection):
			RespondError(w, http.StatusConflict, err.Error(), nil)
		default:
			RespondError(w, http.StatusInternalServerError, "internal error", nil)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
