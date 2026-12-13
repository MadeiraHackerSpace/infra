package reaper

import (
	"context"
	"log"
	"time"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/incusclient"
)

// ReapExpired varre todas as instâncias e destrói aquelas cujo TTL venceu antes de now.
func ReapExpired(mgr *incusclient.SafeManager, now time.Time) int {
	labs, err := mgr.ListUserLabs("")
	if err != nil {
		log.Printf("[REAPER] Erro ao listar labs: %v", err)
		return 0
	}

	destroyed := 0
	for _, lab := range labs {
		if !lab.ExpiresAt.IsZero() && now.After(lab.ExpiresAt) {
			log.Printf("[REAPER] Destruindo lab expirado: %s (owner: %s)", lab.Name, lab.Owner)
			if err := mgr.DestroyLab(lab.Owner, lab.Name); err != nil {
				log.Printf("[REAPER] Falha ao destruir %s: %v", lab.Name, err)
				continue
			}
			destroyed++
		}
	}
	return destroyed
}

// StartTTLReaper inicia o worker periódico em background para limpeza de laboratórios expirados.
func StartTTLReaper(ctx context.Context, mgr *incusclient.SafeManager, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("[REAPER] Worker de limpeza de TTL iniciado (intervalo: %s)", interval)

	for {
		select {
		case <-ctx.Done():
			log.Println("[REAPER] Encerrando worker de limpeza.")
			return
		case <-ticker.C:
			ReapExpired(mgr, time.Now().UTC())
		}
	}
}
