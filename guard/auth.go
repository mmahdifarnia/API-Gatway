package guard

import (
	"context"
	"errors"

	"gitlab.testiny.ir/mirror-map/backend/api-gateway_ms/middleware"
)

var (
	ErrUnauthorized = errors.New("unauthorized: authentication required")
	ErrForbidden    = errors.New("forbidden: insufficient permissions")
)

// GetCurrentUser extracts the authenticated user from GraphQL context
func GetUserContext(ctx context.Context) (*middleware.AuthenticatedUser, error) {
	user := ctx.Value("user")
	if user == nil {
		return nil, ErrUnauthorized
	}

	authenticatedUser, ok := user.(*middleware.AuthenticatedUser)
	if !ok {
		return nil, ErrUnauthorized
	}

	return authenticatedUser, nil
}

// RequireAuth ensures the user is authenticated
func RequireAuth(ctx context.Context) (*middleware.AuthenticatedUser, error) {
	return GetUserContext(ctx)
}
