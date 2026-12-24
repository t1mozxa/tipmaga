package middleware

import (
	"context"
	"net/http"
	"strings"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"tipmaga-pz10/internal/platform/jwt"
)

type ctxKey int

const ctxClaimsKey ctxKey = iota

// AuthN извлекает Bearer-токен, валидирует его и кладёт клеймы в context.
func AuthN(v jwt.Validator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			if h == "" || !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			raw := strings.TrimPrefix(h, "Bearer ")
			claims, err := v.Parse(raw)
			if err != nil {
				http.Error(w, "unauthorized", http.StatusUnauthorized)
				return
			}
			ctx := context.WithValue(r.Context(), ctxClaimsKey, jwtlib.MapClaims(claims))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ClaimsFrom — безопасный доступ к клеймам из обработчика.
func ClaimsFrom(r *http.Request) jwtlib.MapClaims {
	claims, _ := r.Context().Value(ctxClaimsKey).(jwtlib.MapClaims)
	return claims
}
