// Package config: configuração do usuário em JSON (%LOCALAPPDATA%\Orbe\config.json).
// Configuração de projeto nunca remapeia teclas nem muda segurança (SPEC 7.2).
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Config struct {
	TabWidth    int               `json:"tabWidth"`
	Explorer    bool              `json:"explorer"`
	Keybindings map[string]string `json:"keybindings"`
	OSC52       bool              `json:"osc52"` // opt-in; padrão desligado
}

func Default() Config { return Config{TabWidth: 4, Explorer: true, Keybindings: map[string]string{}} }
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Orbe", "config.json"), nil
}
func Load() Config {
	c := Default()
	p, err := Path()
	if err != nil {
		return c
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return c
	}
	_ = json.Unmarshal(data, &c)
	if c.TabWidth <= 0 {
		c.TabWidth = 4
	}
	return c
}
