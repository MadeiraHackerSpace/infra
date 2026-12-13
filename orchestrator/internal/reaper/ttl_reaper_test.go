package reaper

import (
	"errors"
	"testing"
	"time"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/config"
	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/incusclient"
	"github.com/lxc/incus/v6/shared/api"
)

type fakeClient struct {
	instances map[string]api.Instance
}

func (f *fakeClient) GetInstances(_ api.InstanceType) ([]api.Instance, error) {
	out := make([]api.Instance, 0, len(f.instances))
	for _, inst := range f.instances {
		out = append(out, inst)
	}
	return out, nil
}

func (f *fakeClient) GetInstance(name string) (*api.Instance, string, error) {
	inst, ok := f.instances[name]
	if !ok {
		return nil, "", errors.New("not found")
	}
	cp := inst
	return &cp, "etag", nil
}

func (f *fakeClient) CreateInstance(req api.InstancesPost) error {
	f.instances[req.Name] = api.Instance{
		Name:   req.Name,
		Status: "Running",
		InstancePut: api.InstancePut{
			Profiles: req.Profiles,
			Config:   req.Config,
		},
	}
	return nil
}

func (f *fakeClient) UpdateInstanceState(name string, state api.InstanceStatePut) error {
	inst, ok := f.instances[name]
	if !ok {
		return errors.New("not found")
	}
	if state.Action == "stop" {
		inst.Status = "Stopped"
	}
	f.instances[name] = inst
	return nil
}

func (f *fakeClient) DeleteInstance(name string) error {
	delete(f.instances, name)
	return nil
}

func TestReapExpired_RemovesOnlyExpiredLabs(t *testing.T) {
	now := time.Now().UTC()
	fc := &fakeClient{
		instances: map[string]api.Instance{
			"lab-alice-expired": {
				Name:   "lab-alice-expired",
				Status: "Running",
				InstancePut: api.InstancePut{
					Config: map[string]string{
						"user.mhc.owner":      "@alice",
						"user.mhc.template":   "alpine",
						"user.mhc.expires_at": now.Add(-10 * time.Minute).Format(time.RFC3339),
					},
				},
			},
			"lab-bob-active": {
				Name:   "lab-bob-active",
				Status: "Running",
				InstancePut: api.InstancePut{
					Config: map[string]string{
						"user.mhc.owner":      "@bob",
						"user.mhc.template":   "debian-13",
						"user.mhc.expires_at": now.Add(2 * time.Hour).Format(time.RFC3339),
					},
				},
			},
		},
	}

	mgr := incusclient.NewSafeManagerWithClient(fc, config.DefaultPolicy())
	destroyed := ReapExpired(mgr, now)

	if destroyed != 1 {
		t.Fatalf("esperava destruir 1 lab expirado, destruiu %d", destroyed)
	}
	if _, exists := fc.instances["lab-alice-expired"]; exists {
		t.Fatal("lab expirado deveria ter sido removido")
	}
	if _, exists := fc.instances["lab-bob-active"]; !exists {
		t.Fatal("lab ativo não deveria ter sido removido")
	}
}
