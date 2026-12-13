package incusclient

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/config"
	"github.com/lxc/incus/v6/shared/api"
)

type mockClient struct {
	instances map[string]api.Instance
	createErr error
	startErr  error
	stopErr   error
	deleteErr error
}

func newMockClient() *mockClient {
	return &mockClient{
		instances: make(map[string]api.Instance),
	}
}

func (m *mockClient) GetInstances(instanceType api.InstanceType) ([]api.Instance, error) {
	var out []api.Instance
	for _, inst := range m.instances {
		out = append(out, inst)
	}
	return out, nil
}

func (m *mockClient) GetInstance(name string) (*api.Instance, string, error) {
	inst, ok := m.instances[name]
	if !ok {
		return nil, "", errors.New("not found")
	}
	copyInst := inst
	return &copyInst, "etag", nil
}

func (m *mockClient) CreateInstance(req api.InstancesPost) error {
	if m.createErr != nil {
		return m.createErr
	}
	m.instances[req.Name] = api.Instance{
		Name:   req.Name,
		Status: "Stopped",
		InstancePut: api.InstancePut{
			Profiles: req.Profiles,
			Config:   req.Config,
		},
	}
	return nil
}

func (m *mockClient) UpdateInstanceState(name string, state api.InstanceStatePut) error {
	if state.Action == "start" && m.startErr != nil {
		return m.startErr
	}
	if state.Action == "stop" && m.stopErr != nil {
		return m.stopErr
	}
	inst, ok := m.instances[name]
	if !ok {
		return errors.New("not found")
	}
	if state.Action == "start" {
		inst.Status = "Running"
	} else if state.Action == "stop" {
		inst.Status = "Stopped"
	}
	m.instances[name] = inst
	return nil
}

func (m *mockClient) DeleteInstance(name string) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	delete(m.instances, name)
	return nil
}

func TestProvisionLab_SuccessAndSanitization(t *testing.T) {
	mc := newMockClient()
	mgr := NewSafeManagerWithClient(mc, config.DefaultPolicy())

	lab, err := mgr.ProvisionLab(LabRequest{
		Owner:        "@MendSec_Admin",
		LabName:      "CTF_Target_01",
		TemplateKey:  "debian-13",
		InstanceType: "container",
		TTL:          2 * time.Hour,
	})
	if err != nil {
		t.Fatalf("esperava sucesso, obteve erro: %v", err)
	}

	if !strings.HasPrefix(lab.Name, "lab-mendsec-admin-ctf-target-01") {
		t.Fatalf("nome sanitizado inesperado: %s", lab.Name)
	}
	if lab.Status != "Running" {
		t.Fatalf("esperava status Running, obteve: %s", lab.Status)
	}

	inst, ok := mc.instances[lab.Name]
	if !ok {
		t.Fatalf("instância não foi registrada no mock")
	}
	if len(inst.Profiles) != 1 || inst.Profiles[0] != "mhc-sandbox-restricted" {
		t.Fatalf("profile restrito obrigatório não aplicado: %v", inst.Profiles)
	}
	if inst.Config["user.mhc.owner"] != "@MendSec_Admin" {
		t.Fatalf("owner incorreto nos metadados: %s", inst.Config["user.mhc.owner"])
	}
}

func TestProvisionLab_RejectsDisallowedTemplate(t *testing.T) {
	mc := newMockClient()
	mgr := NewSafeManagerWithClient(mc, config.DefaultPolicy())

	_, err := mgr.ProvisionLab(LabRequest{
		Owner:       "@alice",
		LabName:     "test",
		TemplateKey: "kali-privileged-backdoor",
	})
	if err == nil {
		t.Fatal("esperava erro para template não permitido, mas retornou nil")
	}
}

func TestProvisionLab_EnforcesUserQuota(t *testing.T) {
	mc := newMockClient()
	policy := config.DefaultPolicy()
	policy.MaxLabsPerUser = 1
	mgr := NewSafeManagerWithClient(mc, policy)

	_, err := mgr.ProvisionLab(LabRequest{
		Owner:       "@bob",
		LabName:     "lab1",
		TemplateKey: "alpine",
	})
	if err != nil {
		t.Fatalf("primeiro lab deveria passar: %v", err)
	}

	_, err = mgr.ProvisionLab(LabRequest{
		Owner:       "@bob",
		LabName:     "lab2",
		TemplateKey: "alpine",
	})
	if err == nil {
		t.Fatal("esperava erro de cota no segundo lab")
	}
}

func TestProvisionLab_ClampsTTLToDefaultWhenOutOfRange(t *testing.T) {
	mc := newMockClient()
	policy := config.DefaultPolicy()
	mgr := NewSafeManagerWithClient(mc, policy)

	before := time.Now().UTC()
	lab, err := mgr.ProvisionLab(LabRequest{
		Owner:       "@carol",
		LabName:     "long-lab",
		TemplateKey: "ubuntu",
		TTL:         999 * time.Hour,
	})
	if err != nil {
		t.Fatalf("esperava sucesso com TTL ajustado: %v", err)
	}

	diff := lab.ExpiresAt.Sub(before)
	if diff < 3*time.Hour+55*time.Minute || diff > 4*time.Hour+5*time.Minute {
		t.Fatalf("esperava TTL padrão de ~4h, obteve %v", diff)
	}
}

func TestDestroyLab_DeniesOtherOwner(t *testing.T) {
	mc := newMockClient()
	mgr := NewSafeManagerWithClient(mc, config.DefaultPolicy())

	lab, err := mgr.ProvisionLab(LabRequest{
		Owner:       "@alice",
		LabName:     "secret",
		TemplateKey: "alpine",
	})
	if err != nil {
		t.Fatalf("falha ao provisionar: %v", err)
	}

	err = mgr.DestroyLab("@eve", lab.Name)
	if err == nil {
		t.Fatal("esperava acesso negado ao tentar destruir lab de outro membro")
	}

	if err := mgr.DestroyLab("@alice", lab.Name); err != nil {
		t.Fatalf("dono deveria conseguir destruir próprio lab: %v", err)
	}
}
