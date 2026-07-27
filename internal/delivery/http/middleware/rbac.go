package middleware

import (
	"errors"
	"net/http"

	"goaconly/internal/domain"
)

// RequireRole — middleware, ограничивающий доступ к роуту по ролям.
func RequireRole(allowed ...domain.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, err := GetRoleFromContext(r.Context())
			if err != nil {
				responseError(w, http.StatusUnauthorized, errors.New("role not found in context"))
				return
			}

			for _, a := range allowed {
				if role == a {
					next.ServeHTTP(w, r)
					return
				}
			}

			responseError(w, http.StatusForbidden, errors.New("insufficient permissions for this action"))
		})
	}
}
