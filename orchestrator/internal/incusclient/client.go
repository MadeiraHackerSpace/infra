package incusclient

import (
	"fmt"

	"github.com/MadeiraHackerSpace/infra/orchestrator/internal/config"
	incus "github.com/lxc/incus/v6/client"
	"github.com/lxc/incus/v6/shared/api"
)

// InstanceClient abstrai as chamadas ao daemon Incus para permitir testes unitários com mock.
type InstanceClient interface {
	GetInstances(instanceType api.InstanceType) ([]api.Instance, error)
	GetInstance(name string) (*api.Instance, string, error)
	CreateInstance(req api.InstancesPost) error
	UpdateInstanceState(name string, state api.InstanceStatePut) error
	DeleteInstance(name string) error
}

type realIncusClient struct {
	server incus.InstanceServer
}

func (r *realIncusClient) GetInstances(instanceType api.InstanceType) ([]api.Instance, error) {
	return r.server.GetInstances(instanceType)
}

func (r *realIncusClient) GetInstance(name string) (*api.Instance, string, error) {
	return r.server.GetInstance(name)
}

func (r *realIncusClient) CreateInstance(req api.InstancesPost) error {
	op, err := r.server.CreateInstance(req)
	if err != nil {
		return fmt.Errorf("erro ao solicitar criação no Incus: %w", err)
	}
	if err := op.Wait(); err != nil {
		return fmt.Errorf("erro durante provisionamento da instância: %w", err)
	}
	return nil
}

func (r *realIncusClient) UpdateInstanceState(name string, state api.InstanceStatePut) error {
	op, err := r.server.UpdateInstanceState(name, state, "")
	if err != nil {
		return err
	}
	return op.Wait()
}

func (r *realIncusClient) DeleteInstance(name string) error {
	op, err := r.server.DeleteInstance(name)
	if err != nil {
		return err
	}
	return op.Wait()
}

// SafeManager encapsula as operações permitidas sobre o projeto isolado mhc-labs.
type SafeManager struct {
	client InstanceClient
	policy config.PolicyConfig
}

// NewSafeManager conecta ao Unix socket do Incus e isola as operações no projeto configurado.
func NewSafeManager(policy config.PolicyConfig) (*SafeManager, error) {
	c, err := incus.ConnectIncusUnix(policy.IncusSocketPath, nil)
	if err != nil {
		return nil, fmt.Errorf("falha ao conectar no socket do Incus: %w", err)
	}

	projectClient := c.UseProject(policy.LabsProject)
	return &SafeManager{
		client: &realIncusClient{server: projectClient},
		policy: policy,
	}, nil
}

// NewSafeManagerWithClient cria um SafeManager com cliente injetado (útil para testes).
func NewSafeManagerWithClient(client InstanceClient, policy config.PolicyConfig) *SafeManager {
	return &SafeManager{
		client: client,
		policy: policy,
	}
}
