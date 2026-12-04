package vimmcp

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestInstallProjectMCP(t *testing.T) {
	for _, tc := range []struct {
		name, existing string
		wantErr        bool
	}{
		{"新项目", "", false},
		{"保留其他设置", "model = 'gpt-6.2'\n[mcp_servers.other]\ncommand = 'other-server'\n", false},
		{"更新已有服务", "[mcp_servers.daily-vim]\nurl = 'https://example.test/mcp'\n", false},
		{"保留无效原文", "[not valid", true},
		{"拒绝错误的表结构", "mcp_servers = 'invalid'\n", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			project := filepath.Join(t.TempDir(), "project with spaces")
			path := filepath.Join(project, ".codex", "config.toml")
			if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
				t.Fatal(err)
			}
			if tc.existing != "" {
				if err := os.WriteFile(path, []byte(tc.existing), 0600); err != nil {
					t.Fatal(err)
				}
			}
			installed, err := Install(project, "daily-vim", "practice files")
			if (err != nil) != tc.wantErr {
				t.Fatalf("Install() = %q, %v", installed, err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantErr {
				if string(data) != tc.existing {
					t.Fatal("失败时覆盖了已有配置")
				}
				return
			}
			var config map[string]any
			if err := toml.Unmarshal(data, &config); err != nil {
				t.Fatal(err)
			}
			server := config["mcp_servers"].(map[string]any)["daily-vim"].(map[string]any)
			if installed != path || server["command"] != filepath.Join(project, "daily-vim") || server["cwd"] != project || server["enabled"] != true {
				t.Fatal("项目路径或服务配置不正确", server)
			}
			wantArgs := []any{"-mcp", "-dir", filepath.Join(project, "practice files")}
			if !reflect.DeepEqual(server["args"], wantArgs) {
				t.Fatal("包含空格的参数发生变化", server["args"])
			}
			if tc.name == "保留其他设置" {
				if config["model"] != "gpt-6.2" || config["mcp_servers"].(map[string]any)["other"].(map[string]any)["command"] != "other-server" {
					t.Fatal("覆盖了其他项目设置", config)
				}
			}
			if _, err := Install(project, "daily-vim", "practice files"); err != nil {
				t.Fatal(err)
			}
			again, err := os.ReadFile(path)
			if err != nil || string(again) != string(data) {
				t.Fatal("重复安装改变了配置", err)
			}
		})
	}
}
