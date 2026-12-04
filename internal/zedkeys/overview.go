package zedkeys

import (
	"slices"
	"strings"
)

type Overview struct {
	Readable      bool              `json:"readable"`
	Bindings      map[string]string `json:"bindings"`
	UncertainKeys []string          `json:"uncertain_keys"`
}

// Overview 只返回适用于练习编辑区的动作名称，不包含动作参数中的用户数据。
func (m Keymap) Overview() Overview {
	result := Overview{Readable: !m.unreadable, Bindings: map[string]string{}, UncertainKeys: []string{}}
	for key := range m.bindings {
		if action, ok := m.Action(key); ok {
			result.Bindings[key] = action
		}
	}
	for key := range m.ambiguous {
		result.UncertainKeys = append(result.UncertainKeys, key)
	}
	slices.Sort(result.UncertainKeys)
	return result
}

func (m Keymap) AlternativeAvailable(keys string) bool {
	if strings.HasPrefix(keys, "<Ctrl-q>") {
		action, ok := m.Action("ctrl-q")
		return !ok || action == "vim::ToggleVisualBlock"
	}
	return true
}
