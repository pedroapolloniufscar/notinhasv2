package middleware

import (
	"net/http"

	"github.com/google/uuid"
)

// RequireAdmin blocks non-admin roles from the route.
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RoleFromCtx(r.Context()) != "admin" {
			http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// TenantID is a convenience alias so handlers don't import middleware directly.
func TenantID(r *http.Request) uuid.UUID {
	return CompanyIDFromCtx(r.Context())
}
