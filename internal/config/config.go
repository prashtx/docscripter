package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const dirName = "docscripter"

// Config holds persistent tool configuration.
type Config struct {
	ScriptID     string `json:"script_id"`
	DeploymentID string `json:"deployment_id"`
}

// Dir returns the config directory path, creating it if necessary.
func Dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, dirName)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", err
	}
	return dir, nil
}

// CredentialsPath returns the default credentials.json path.
func CredentialsPath(configDir string) string {
	return filepath.Join(configDir, "credentials.json")
}

// TokenPath returns the token.json path.
func TokenPath(configDir string) string {
	return filepath.Join(configDir, "token.json")
}

func configPath(configDir string) string {
	return filepath.Join(configDir, "config.json")
}

// Load reads the config from disk.
func Load(configDir string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(configPath(configDir))
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(data, &cfg)
	return cfg, err
}

// Save writes the config to disk.
func Save(configDir string, cfg Config) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(configDir), data, 0600)
}
