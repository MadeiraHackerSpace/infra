package config

import "time"

// PolicyConfig define as políticas de segurança, cotas e templates permitidos pelo MHC.
type PolicyConfig struct {
	IncusSocketPath   string
	LabsProject       string
	RestrictedProfile string
	DefaultTTL        time.Duration
	MaxTTL            time.Duration
	MaxLabsPerUser    int
	AllowedTemplates  map[string]string // alias -> fingerprint/imagem local
}

// DefaultPolicy retorna a política padrão de segurança para o projeto mhc-labs.
func DefaultPolicy() PolicyConfig {
	return PolicyConfig{
		IncusSocketPath:   "/var/lib/incus/unix.socket",
		LabsProject:       "mhc-labs",
		RestrictedProfile: "mhc-sandbox-restricted",
		DefaultTTL:        4 * time.Hour,
		MaxTTL:            24 * time.Hour,
		MaxLabsPerUser:    2,
		AllowedTemplates: map[string]string{
			"debian-13": "images:debian/13",
			"alpine":    "images:alpine/3.20",
			"ubuntu":    "images:ubuntu/24.04",
		},
	}
}
