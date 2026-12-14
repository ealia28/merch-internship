package handler

import (
	"context"
	"net/http"
	"strings"
)

type TokenParser interface {
	Parse(token string) (int64, error)
}

type userIDContextKey struct{}

func setUserID(ctx context.Context, userID int64) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

func userIDFromContext(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(int64)
	return userID, ok
}
func RequireAuthenticator(parser TokenParser, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		userID, err := parser.Parse(parts[1])
		if err != nil {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}

		if userID <= 0 {
			writeError(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		r = r.WithContext(setUserID(r.Context(), userID))
		next.ServeHTTP(w, r)
	})
}
