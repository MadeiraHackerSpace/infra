package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/api"
	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/config"
	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/incusclient"
	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/reaper"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] == "serve" {
		runServer()
		return
	}

	switch os.Args[1] {
	case "lab":
		runLabCLI(os.Args[2:])
	case "-h", "--help", "help":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Subcomando desconhecido: %s\n\n", os.Args[1])
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println(`mhc-ctl - Orquestrador seguro de laboratórios efêmeros do MHC

Uso:
  mhc-ctl serve                          Inicia o daemon HTTP e o TTL Reaper (padrão)
  mhc-ctl lab list   --owner <user>      Lista os laboratórios do membro
  mhc-ctl lab create --owner <user> --name <nome> [--template debian-13] [--type container] [--ttl 4]
  mhc-ctl lab destroy --owner <user> --name <nome-instancia>`)
}

func runServer() {
	policy := config.DefaultPolicy()
	mgr, err := incusclient.NewSafeManager(policy)
	if err != nil {
		log.Fatalf("Erro fatal na inicialização: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go reaper.StartTTLReaper(ctx, mgr, 5*time.Minute)

	srv := &http.Server{
		Addr:         "127.0.0.1:8090",
		Handler:      api.NewRouter(mgr),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		log.Println("[API] mhc-orchestrator escutando em 127.0.0.1:8090")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro no servidor HTTP: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("[API] Desligando servidor...")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func runLabCLI(args []string) {
	if len(args) == 0 {
		printUsage()
		os.Exit(2)
	}

	policy := config.DefaultPolicy()
	mgr, err := incusclient.NewSafeManager(policy)
	if err != nil {
		log.Fatalf("Erro ao conectar ao Incus: %v", err)
	}

	switch args[0] {
	case "list":
		fs := flag.NewFlagSet("lab list", flag.ExitOnError)
		owner := fs.String("owner", "", "Identificador do membro")
		_ = fs.Parse(args[1:])
		labs, err := mgr.ListUserLabs(*owner)
		if err != nil {
			log.Fatalf("Erro ao listar labs: %v", err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(labs)

	case "create":
		fs := flag.NewFlagSet("lab create", flag.ExitOnError)
		owner := fs.String("owner", "", "Identificador do membro")
		name := fs.String("name", "", "Nome do laboratório")
		tmpl := fs.String("template", "debian-13", "Template permitido")
		instType := fs.String("type", "container", "container ou virtual-machine")
		ttlHours := fs.Int("ttl", 4, "TTL em horas")
		_ = fs.Parse(args[1:])

		lab, err := mgr.ProvisionLab(incusclient.LabRequest{
			Owner:        *owner,
			LabName:      *name,
			TemplateKey:  *tmpl,
			InstanceType: *instType,
			TTL:          time.Duration(*ttlHours) * time.Hour,
		})
		if err != nil {
			log.Fatalf("Erro ao criar lab: %v", err)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(lab)

	case "destroy":
		fs := flag.NewFlagSet("lab destroy", flag.ExitOnError)
		owner := fs.String("owner", "", "Identificador do membro")
		name := fs.String("name", "", "Nome da instância")
		_ = fs.Parse(args[1:])

		if err := mgr.DestroyLab(*owner, *name); err != nil {
			log.Fatalf("Erro ao destruir lab: %v", err)
		}
		fmt.Printf("Laboratório %s destruído com sucesso.\n", *name)

	default:
		printUsage()
		os.Exit(2)
	}
}
