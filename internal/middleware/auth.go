package middleware

import (
	"context"
	"net/http"
	"strings"

	"blog-rest-api/pkg/auth"
)

type userIDKey struct{}

func UserID(r *http.Request) int {
	id, _ := r.Context().Value(userIDKey{}).(int)
	return id
}

func RequireAuth(tokens *auth.JWTManager, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fields := strings.Fields(r.Header.Get("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			w.Header().Set("WWW-Authenticate", "Bearer")
			WriteError(w, http.StatusUnauthorized, "нужен заголовок Authorization: Bearer <token>")
			return
		}
		id, err := tokens.ValidateToken(fields[1])
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			WriteError(w, http.StatusUnauthorized, err.Error())
			return
		}
		ctx := context.WithValue(r.Context(), userIDKey{}, id)
		next(w, r.WithContext(ctx))
	}
}
