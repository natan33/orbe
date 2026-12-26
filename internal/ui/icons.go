package ui

import (
	"path/filepath"
	"strings"
)

// Ícones em texto inspirados no Material Icon Theme (sem assets dele):
// glyph Nerd Font quando disponível, fallback ASCII/unicode simples.
func Icon(name string, dir bool) string {
	if dir {
		switch strings.ToLower(filepath.Base(name)) {
		case ".git":
			return ""
		case "node_modules":
			return ""
		case "src", "internal", "cmd":
			return ""
		}
		return ""
	}
	base := strings.ToLower(filepath.Base(name))
	switch base {
	case "dockerfile":
		return ""
	case "makefile":
		return ""
	case ".gitignore", ".gitattributes":
		return ""
	case "go.mod", "go.sum":
		return ""
	case "package.json":
		return ""
	case "readme.md":
		return "󰂺"
	}
	switch strings.ToLower(filepath.Ext(base)) {
	case ".py":
		return ""
	case ".go":
		return ""
	case ".js", ".mjs", ".cjs":
		return ""
	case ".ts", ".tsx":
		return ""
	case ".html":
		return ""
	case ".css":
		return ""
	case ".rs":
		return ""
	case ".md":
		return ""
	case ".json":
		return ""
	case ".sh", ".bash", ".ps1":
		return ""
	case ".sql":
		return ""
	case ".php":
		return ""
	case ".r":
		return "󰟔"
	case ".png", ".jpg", ".jpeg", ".gif", ".svg":
		return ""
	case ".zip", ".tar", ".gz":
		return ""
	case ".env":
		return "󰌆"
	}
	if strings.HasPrefix(base, ".env") {
		return "󰌆"
	}
	return "󰈙"
}
