package api

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/incusclient"
)

// NewRouter registra os endpoints HTTP do mhc-orchestrator.
func NewRouter(mgr *incusclient.SafeManager) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"mhc-orchestrator"}`))
	})

	protected := http.NewServeMux()

	protected.HandleFunc("GET /api/v1/labs", func(w http.ResponseWriter, r *http.Request) {
		owner := OwnerFromContext(r.Context())
		labs, err := mgr.ListUserLabs(owner)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(labs)
	})

	protected.HandleFunc("POST /api/v1/labs", func(w http.ResponseWriter, r *http.Request) {
		owner := OwnerFromContext(r.Context())

		var payload struct {
			Name     string `json:"name"`
			Template string `json:"template"`
			Type     string `json:"type"`
			TTLHours int    `json:"ttl_hours"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "payload inválido", http.StatusBadRequest)
			return
		}

		lab, err := mgr.ProvisionLab(incusclient.LabRequest{
			Owner:        owner,
			LabName:      payload.Name,
			TemplateKey:  payload.Template,
			InstanceType: payload.Type,
			TTL:          time.Duration(payload.TTLHours) * time.Hour,
		})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(lab)
	})

	protected.HandleFunc("DELETE /api/v1/labs/{name}", func(w http.ResponseWriter, r *http.Request) {
		owner := OwnerFromContext(r.Context())
		labName := strings.TrimSpace(r.PathValue("name"))
		if labName == "" {
			http.Error(w, "nome do laboratório obrigatório", http.StatusBadRequest)
			return
		}
		if err := mgr.DestroyLab(owner, labName); err != nil {
			status := http.StatusBadRequest
			if strings.Contains(err.Error(), "acesso negado") {
				status = http.StatusForbidden
			} else if strings.Contains(err.Error(), "não encontrado") {
				status = http.StatusNotFound
			}
			http.Error(w, err.Error(), status)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.Handle("/api/", TailscaleAuthMiddleware(protected))
	return mux
}
