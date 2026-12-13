package incusclient

import (
	"fmt"
	"strings"
	"time"

	"github.com/lxc/incus/v6/shared/api"
)

// LabRequest representa uma solicitação de provisionamento de laboratório efêmero.
type LabRequest struct {
	Owner        string
	LabName      string
	TemplateKey  string
	InstanceType string // "container" ou "virtual-machine"
	TTL          time.Duration
}

// LabInfo representa o estado resumido de um laboratório gerenciado pelo MHC.
type LabInfo struct {
	Name      string    `json:"name"`
	Owner     string    `json:"owner"`
	Status    string    `json:"status"`
	Template  string    `json:"template"`
	ExpiresAt time.Time `json:"expires_at"`
}

// ProvisionLab valida políticas, cotas e cria uma instância isolada no Incus.
func (m *SafeManager) ProvisionLab(req LabRequest) (*LabInfo, error) {
	if strings.TrimSpace(req.Owner) == "" {
		return nil, fmt.Errorf("identidade do membro obrigatória")
	}
	if strings.TrimSpace(req.LabName) == "" {
		return nil, fmt.Errorf("nome do laboratório obrigatório")
	}

	imageAlias, ok := m.policy.AllowedTemplates[req.TemplateKey]
	if !ok {
		return nil, fmt.Errorf("template não permitido pela política do MHC: %s", req.TemplateKey)
	}

	if req.TTL <= 0 || req.TTL > m.policy.MaxTTL {
		req.TTL = m.policy.DefaultTTL
	}

	existing, err := m.ListUserLabs(req.Owner)
	if err != nil {
		return nil, err
	}
	if len(existing) >= m.policy.MaxLabsPerUser {
		return nil, fmt.Errorf("limite de %d laboratórios simultâneos atingido para %s", m.policy.MaxLabsPerUser, req.Owner)
	}

	sanitizedName := fmt.Sprintf("lab-%s-%s", sanitize(req.Owner), sanitize(req.LabName))
	expiresAt := time.Now().UTC().Add(req.TTL)

	instType := api.InstanceTypeContainer
	if req.InstanceType == "virtual-machine" {
		instType = api.InstanceTypeVM
	}

	createReq := api.InstancesPost{
		Name: sanitizedName,
		Type: instType,
		Source: api.InstanceSource{
			Type:  "image",
			Alias: imageAlias,
		},
		InstancePut: api.InstancePut{
			Profiles: []string{m.policy.RestrictedProfile},
			Config: map[string]string{
				"user.mhc.owner":      req.Owner,
				"user.mhc.template":   req.TemplateKey,
				"user.mhc.expires_at": expiresAt.Format(time.RFC3339),
			},
		},
	}

	if err := m.client.CreateInstance(createReq); err != nil {
		return nil, err
	}

	startReq := api.InstanceStatePut{
		Action:  "start",
		Timeout: 30,
	}
	if err := m.client.UpdateInstanceState(sanitizedName, startReq); err != nil {
		return nil, fmt.Errorf("instância criada, mas falhou ao iniciar: %w", err)
	}

	return &LabInfo{
		Name:      sanitizedName,
		Owner:     req.Owner,
		Status:    "Running",
		Template:  req.TemplateKey,
		ExpiresAt: expiresAt,
	}, nil
}

// ListUserLabs lista os laboratórios ativos; se owner for vazio, lista todos do projeto.
func (m *SafeManager) ListUserLabs(owner string) ([]LabInfo, error) {
	instances, err := m.client.GetInstances(api.InstanceTypeAny)
	if err != nil {
		return nil, err
	}

	result := make([]LabInfo, 0)
	for _, inst := range instances {
		if owner != "" && inst.Config["user.mhc.owner"] != owner {
			continue
		}
		exp, _ := time.Parse(time.RFC3339, inst.Config["user.mhc.expires_at"])
		result = append(result, LabInfo{
			Name:      inst.Name,
			Owner:     inst.Config["user.mhc.owner"],
			Status:    inst.Status,
			Template:  inst.Config["user.mhc.template"],
			ExpiresAt: exp,
		})
	}
	return result, nil
}

// DestroyLab para e remove uma instância, validando a propriedade do membro.
func (m *SafeManager) DestroyLab(owner, labName string) error {
	inst, _, err := m.client.GetInstance(labName)
	if err != nil {
		return fmt.Errorf("laboratório não encontrado: %w", err)
	}
	if inst.Config["user.mhc.owner"] != owner {
		return fmt.Errorf("acesso negado: instância pertence a outro membro")
	}

	if inst.Status == "Running" {
		_ = m.client.UpdateInstanceState(labName, api.InstanceStatePut{
			Action:  "stop",
			Force:   true,
			Timeout: 15,
		})
	}

	return m.client.DeleteInstance(labName)
}

func sanitize(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "@", "")
	s = strings.ReplaceAll(s, "_", "-")
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 16 {
		return strings.TrimRight(out[:16], "-")
	}
	if out == "" {
		return "lab"
	}
	return out
}
