// Package i18n loads the text resources shared by the CLI and the TUI.
package i18n

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed data/*/*.json
var resources embed.FS

const Default = "en"

type Bundle struct {
	Locale string
	text   map[string]string
}

func Load(locale string) (Bundle, error) {
	code := strings.ToLower(strings.ReplaceAll(locale, "_", "-"))
	code, _, _ = strings.Cut(code, "-")
	if code == "" {
		code = Default
	}
	if code != "en" && code != "zh" {
		en, err := Load(Default)
		if err != nil {
			return Bundle{}, err
		}
		return Bundle{}, errors.New(en.T("lang.unsupported", locale))
	}
	b := Bundle{Locale: code, text: map[string]string{}}
	files, err := fs.Glob(resources, "data/"+code+"/*.json")
	if err != nil {
		return Bundle{}, err
	}
	for _, name := range files {
		data, err := resources.ReadFile(name)
		if err != nil {
			return Bundle{}, err
		}
		if err := json.Unmarshal(data, &b.text); err != nil {
			return Bundle{}, fmt.Errorf("%s: %w", name, err)
		}
	}
	return b, nil
}

func (b Bundle) T(key string, args ...any) string {
	format, ok := b.text[key]
	if !ok {
		return key
	}
	if len(args) == 0 {
		return format
	}
	return fmt.Sprintf(format, args...)
}
