package middleware

import (
	"context"
	"net/http"
	"strings"
)

type tokenParser interface {
	ParseToken(token string) (int64, error)
}

type contextKey string

const userIDKey contextKey = "userID"

func JWTAuth(parser tokenParser) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			id, err := parser.ParseToken(strings.TrimPrefix(auth, "Bearer "))
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func UserID(ctx context.Context) int64 {
	v := ctx.Value(userIDKey)
	if id, ok := v.(int64); ok {
		return id
	}
	return 0
}
