package zedkeys

import (
	"runtime"
	"testing"
)

func TestEditorScope(t *testing.T) {
	for _, tc := range []struct {
		expr  string
		depth int
	}{
		{"", editorDepth},
		{"Workspace", workspaceDepth},
		{"Pane", paneDepth},
		{"Editor", editorDepth},
		{"Editor && mode == full && extension == go", editorDepth},
		{"VimControl && !menu && vim_mode == normal", editorDepth},
		{"!Terminal && vim_mode == normal", editorDepth},
		{"vim_mode == normal && !menu", editorDepth},
		{"vim_mode == insert", -1},
		{"!Editor && !Terminal", -1},
		{"!helix_mode && (mode == full || Terminal)", editorDepth},
		{"Workspace || Pane && !Editor", workspaceDepth},
		{"(Workspace || Pane) && !Editor", -1},
		{"Workspace && Editor", -1},
		{"Workspace > Pane > Editor && extension != rs", editorDepth},
		{"Pane > Workspace", -1},
		{"Editor && mode != full", -1},
		{"Workspace && vim_mode != normal", workspaceDepth}, // Attribute is absent on Workspace.
	} {
		if got, ok := editorScope(tc.expr); !ok || got != tc.depth {
			t.Errorf("editorScope(%q) = %d, %v; want %d, true", tc.expr, got, ok, tc.depth)
		}
	}
}

func TestOSAppliesAtWorkspace(t *testing.T) {
	os := runtime.GOOS
	switch os {
	case "darwin":
		os = "macos"
	case "freebsd":
		os = "linux"
	}
	for expr, want := range map[string]int{
		"os == " + os:                workspaceDepth,
		"os == " + os + " > Editor":  editorDepth,
		"os == " + os + " && Editor": -1,
	} {
		if got, ok := editorScope(expr); !ok || got != want {
			t.Errorf("%s: got %d, %v; want %d", expr, got, ok, want)
		}
	}
}

func TestUnknownContextIsUncertain(t *testing.T) {
	for _, expr := range []string{
		"editor", "Editor && DebuggerRunning", "!custom_flag", "vim_operator == change",
		"Editor || UnknownFlag", "Editor Terminal", "Editor &&", "(Editor", "Editor)",
		"Editor)(Pane", "Editor & Pane", "mode == (full || normal)", "()",
	} {
		if _, ok := editorScope(expr); ok {
			t.Errorf("%q should be uncertain", expr)
		}
	}
}
