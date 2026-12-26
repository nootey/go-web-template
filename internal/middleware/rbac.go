package middleware

import (
	"context"
	"go-web-template/internal/apperr"
	"net/http"
	"slices"
)

const (
	// RootPermission passes every permission check.
	RootPermission = "system:superadmin"
	// ReadUsersPermission opens the users API.
	ReadUsersPermission = "users:read"
)

var errForbidden = apperr.New(apperr.KindForbidden, "forbidden")

// PermissionStore reads the names of the permissions a user's role has.
type PermissionStore interface {
	ListUserPermissions(ctx context.Context, userID int64) ([]string, error)
}

// RBACMiddleware guards routes by permission. It must run behind the auth middleware.
// It reads the permissions on each request, so a role change applies at once.
type RBACMiddleware struct {
	store PermissionStore
	resp  *apperr.Responder
}

func NewRBACMiddleware(store PermissionStore, resp *apperr.Responder) *RBACMiddleware {
	return &RBACMiddleware{store: store, resp: resp}
}

// RequireAll lets a request through only when the user has every permission in required, or the root permission.
func (m *RBACMiddleware) RequireAll(required ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := GetUserID(r)
			if !ok {
				m.resp.Error(w, r, apperr.New(apperr.KindUnauthorized, "unauthenticated"))
				return
			}

			granted, err := m.store.ListUserPermissions(r.Context(), userID)
			if err != nil {
				m.resp.Error(w, r, err)
				return
			}
			if !slices.Contains(granted, RootPermission) && slices.ContainsFunc(required, func(p string) bool {
				return !slices.Contains(granted, p)
			}) {
				m.resp.Error(w, r, errForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
