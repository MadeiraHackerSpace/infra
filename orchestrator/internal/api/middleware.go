package api

import (
	"context"
	"net/http"
	"strings"
)

type contextKey string

const ownerContextKey contextKey = "mhc_owner"

// TailscaleAuthMiddleware exige o header Tailscale-User-Login propagado pelo proxy reverso
// autenticado na malha self-hosted Headscale (https://github.com/juanfont/headscale).
// A API escuta exclusivamente em 127.0.0.1:8090; o proxy reverso deve terminar TLS 1.3
// (com X25519MLKEM768 híbrido habilitado por padrão em Go 1.24+/Caddy) e descartar
// qualquer header de identidade enviado diretamente pelo cliente.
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
