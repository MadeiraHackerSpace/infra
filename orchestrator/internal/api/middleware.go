package api

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const ownerContextKey contextKey = "mhc_owner"

// TailscaleAuthMiddleware exige o header Tailscale-User-Login injetado pelo Tailscale Serve.
func TailscaleAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		owner := strings.TrimSpace(r.Header.Get("Tailscale-User-Login"))
		if owner == "" {
			http.Error(w, "identidade ausente", http.StatusUnauthorized)
			return
		}
		ctx := context.WithValue(r.Context(), ownerContextKey, owner)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OwnerFromContext extrai a identidade autenticada do contexto da requisição.
func OwnerFromContext(ctx context.Context) string {
	v, _ := ctx.Value(ownerContextKey).(string)
	return v
}
