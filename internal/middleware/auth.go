package middleware

import (
	"context"
	"social-network/internal/domain"
	"net/http"
)

type contextKey string

const userContextKey contextKey = "user"

type AuthMiddleware struct {
	authService domain.AuthService
}

// NewAuthMiddleware creates an AuthMiddleware with the given auth service.
func NewAuthMiddleware(as domain.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: as,
	}
}

// RequireAuth blocks the request with 401 if the session cookie is missing or invalid.
func (m *AuthMiddleware) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		user, err := m.authService.GetUserByToken(cookie.Value)
		if err != nil || user == nil {
			http.Error(w, "invalid or expired session", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userContextKey, user)
		next(w, r.WithContext(ctx))
	}
}

/*
InjectUser optionally injects the authenticated user into the request context.
Unlike RequireAuth, it does not block unauthenticated requests.
*/
func (m *AuthMiddleware) InjectUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session_token")
		if err == nil {
			user, err := m.authService.GetUserByToken(cookie.Value)
			if err == nil && user != nil {
				ctx := context.WithValue(r.Context(), userContextKey, user)
				r = r.WithContext(ctx)
			}
		}
		next(w, r)
	}
}

// GetUserFromContext retrieves the authenticated user stored in the request context.
func GetUserFromContext(ctx context.Context) (*domain.User, bool) {
	user, ok := ctx.Value(userContextKey).(*domain.User)
	return user, ok
}
