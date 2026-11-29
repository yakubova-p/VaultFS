package handler

import (
	"context"
	"net/http"
	"strings"

	"vaultfs/internal/service"
)

type ctxKey int

const userIDKey ctxKey = 1

func Auth(auth *service.AuthService) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token := extractToken(r.Header.Get("Authorization"))
			if token == "" {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			uid, ok := auth.UserIDByToken(token)
			if !ok {
				writeError(w, http.StatusUnauthorized, "unauthorized")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, uid)
			next(w, r.WithContext(ctx))
		}
	}
}

func UserID(r *http.Request) int {
	id, _ := r.Context().Value(userIDKey).(int)
	return id
}

func extractToken(h string) string {
	if h == "" {
		return ""
	}
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	return h
}
