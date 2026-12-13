package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/config"
	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/incusclient"
	incusapi "github.com/lxc/incus/v6/shared/api"
)

type stubClient struct {
	instances map[string]incusapi.Instance
}

func newStubClient() *stubClient {
	return &stubClient{instances: make(map[string]incusapi.Instance)}
}

func (s *stubClient) GetInstances(_ incusapi.InstanceType) ([]incusapi.Instance, error) {
	out := make([]incusapi.Instance, 0, len(s.instances))
	for _, inst := range s.instances {
		out = append(out, inst)
	}
	return out, nil
}

func (s *stubClient) GetInstance(name string) (*incusapi.Instance, string, error) {
	inst, ok := s.instances[name]
	if !ok {
		return nil, "", errors.New("not found")
	}
	cp := inst
	return &cp, "etag", nil
}

func (s *stubClient) CreateInstance(req incusapi.InstancesPost) error {
	s.instances[req.Name] = incusapi.Instance{
		Name:   req.Name,
		Status: "Stopped",
		InstancePut: incusapi.InstancePut{
			Profiles: req.Profiles,
			Config:   req.Config,
		},
	}
	return nil
}

func (s *stubClient) UpdateInstanceState(name string, state incusapi.InstanceStatePut) error {
	inst, ok := s.instances[name]
	if !ok {
		return errors.New("not found")
	}
	if state.Action == "start" {
		inst.Status = "Running"
	} else if state.Action == "stop" {
		inst.Status = "Stopped"
	}
	s.instances[name] = inst
	return nil
}

func (s *stubClient) DeleteInstance(name string) error {
	delete(s.instances, name)
	return nil
}

func TestAPI_HealthAndAuthAndLabLifecycle(t *testing.T) {
	mgr := incusclient.NewSafeManagerWithClient(newStubClient(), config.DefaultPolicy())
	router := NewRouter(mgr)

	// 1. /health sem autenticação deve retornar 200
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 no /health, obteve %d", rec.Code)
	}

	// 2. /api/v1/labs sem header Tailscale-User-Login deve retornar 401
	req = httptest.NewRequest(http.MethodGet, "/api/v1/labs", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("esperava 401 sem autenticação, obteve %d", rec.Code)
	}

	// 3. Criar lab autenticado
	body := []byte(`{"name":"ctf01","template":"alpine","type":"container","ttl_hours":2}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/labs", bytes.NewReader(body))
	req.Header.Set("Tailscale-User-Login", "mendsec@github")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("esperava 201 ao criar lab, obteve %d: %s", rec.Code, rec.Body.String())
	}

	var created incusclient.LabInfo
	if err := json.NewDecoder(rec.Body).Decode(&created); err != nil {
		t.Fatalf("erro ao decodificar resposta: %v", err)
	}

	// 4. Listar labs do usuário
	req = httptest.NewRequest(http.MethodGet, "/api/v1/labs", nil)
	req.Header.Set("Tailscale-User-Login", "mendsec@github")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("esperava 200 ao listar labs, obteve %d", rec.Code)
	}

	// 5. Outro membro tentando deletar deve receber 403
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/labs/"+created.Name, nil)
	req.Header.Set("Tailscale-User-Login", "intruder@github")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("esperava 403 ao tentar deletar lab alheio, obteve %d", rec.Code)
	}

	// 6. Dono deletando recebe 204
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/labs/"+created.Name, nil)
	req.Header.Set("Tailscale-User-Login", "mendsec@github")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("esperava 204 ao deletar próprio lab, obteve %d", rec.Code)
	}
}
