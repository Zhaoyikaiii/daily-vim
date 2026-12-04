package vimmcp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Install 更新当前项目的服务配置，保留其他项目设置及 MCP 服务。
func Install(project, binary, drafts string) (string, error) {
	project, err := filepath.Abs(project)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(binary) {
		binary = filepath.Join(project, binary)
	}
	if !filepath.IsAbs(drafts) {
		drafts = filepath.Join(project, drafts)
	}
	path := filepath.Join(project, ".codex", "config.toml")
	config := map[string]any{}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err == nil {
		if err := toml.Unmarshal(data, &config); err != nil {
			return "", fmt.Errorf("cannot update %s: %w", path, err)
		}
	}
	servers := map[string]any{}
	if value, exists := config["mcp_servers"]; exists {
		var ok bool
		servers, ok = value.(map[string]any)
		if !ok {
			return "", fmt.Errorf("%s: mcp_servers must be a TOML table", path)
		}
	}
	servers["daily-vim"] = map[string]any{
		"command": binary,
		"args":    []string{"-mcp", "-dir", drafts},
		"cwd":     project,
		"enabled": true,
	}
	config["mcp_servers"] = servers
	data, err = toml.Marshal(config)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(file.Name(), path)
	}
	return path, err
}
