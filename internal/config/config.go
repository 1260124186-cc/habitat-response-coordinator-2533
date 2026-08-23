package config

import "strings"

type Settings struct {
	Address     string
	ServiceName string
	Version     string
}

func New(address string) Settings {
	address = strings.TrimSpace(address)
	if address == "" {
		address = ":8080"
	}
	return Settings{Address: address, ServiceName: "habitat-response-coordinator", Version: "1.0.0"}
}
func (s Settings) HealthPayload() map[string]string {
	return map[string]string{"status": "healthy", "service": s.ServiceName, "version": s.Version}
}
