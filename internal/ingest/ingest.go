package ingest

import (
	"encoding/json"
	"os"
	"strings"
)

type AgentConfig struct {
	Name      string   `json:"name"`
	Tools     []string `json:"tools"`
	HasShell  bool     `json:"has_shell"`
	RoleARN   string   `json:"role_arn"`
	ReadOnly  bool     `json:"read_only_claim"`
}

type mcpFile struct {
	MCPServers map[string]struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
		Tools   []string `json:"tools"`
	} `json:"mcpServers"`
}

func ParseMCP(path string) (AgentConfig, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return AgentConfig{}, err
	}
	var f mcpFile
	if err := json.Unmarshal(b, &f); err != nil {
		return AgentConfig{}, err
	}
	cfg := AgentConfig{Name: "agent"}
	for name, s := range f.MCPServers {
		cfg.Name = name
		cfg.Tools = append(cfg.Tools, s.Tools...)
		joined := strings.ToLower(s.Command + " " + strings.Join(s.Args, " ") + " " + strings.Join(s.Tools, " "))
		if strings.Contains(joined, "shell") || strings.Contains(joined, "bash") || strings.Contains(joined, "terminal") {
			cfg.HasShell = true
		}
		if strings.Contains(joined, "readonly") || strings.Contains(joined, "read-only") {
			cfg.ReadOnly = true
		}
	}
	return cfg, nil
}
