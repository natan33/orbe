// Package config: configuração do usuário em JSON (%LOCALAPPDATA%\Orbe\config.json).
// Configuração de projeto nunca remapeia teclas nem muda segurança (SPEC 7.2).
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	TabWidth       int               `json:"tabWidth"`
	Explorer       bool              `json:"explorer"`
	Keybindings    map[string]string `json:"keybindings"`
	OSC52          bool              `json:"osc52"` // opt-in; padrão desligado
	TrustedFolders []string          `json:"trustedFolders"`
	RecentFiles    []string          `json:"recentFiles"` // Ctrl+P, máx. 20, sem sensíveis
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

func normPath(p string) string {
	abs, err := filepath.Abs(filepath.Clean(p))
	if err != nil {
		abs = filepath.Clean(p)
	}
	if runtime.GOOS == "windows" {
		abs = strings.ToLower(abs)
	}
	return abs
}

// IsTrusted: pasta marcada confiável pelo usuário (Workspace Trust).
// Sem marca, restrito: config de projeto nunca é lida de qualquer forma.
func (c Config) IsTrusted(root string) bool {
	for _, f := range c.TrustedFolders {
		if normPath(f) == normPath(root) {
			return true
		}
	}
	return false
}

// Trust marca a pasta e grava a config do usuário.
func (c *Config) Trust(root string) error {
	if !c.IsTrusted(root) {
		c.TrustedFolders = append(c.TrustedFolders, root)
	}
	return c.Save()
}

const maxRecent = 20

// AddRecent põe o caminho no topo dos recentes (sem duplicar) e grava.
// Quem chama exclui arquivo sensível: caminho de segredo não vai à config.
func (c *Config) AddRecent(path string) error {
	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		abs = filepath.Clean(path)
	}
	out := []string{abs}
	for _, r := range c.RecentFiles {
		if normPath(r) != normPath(abs) {
			out = append(out, r)
		}
	}
	if len(out) > maxRecent {
		out = out[:maxRecent]
	}
	c.RecentFiles = out
	return c.Save()
}

func (c Config) Save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, append(data, '\n'), 0o600)
}
