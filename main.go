package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"daily-vim/internal/catalog"
	"daily-vim/internal/training"
	"daily-vim/internal/ui"
)

func run(args []string) error {
	opts, lang, err := parseOptions(args)
	if err != nil {
		return err
	}
	project, err := os.Getwd()
	if err != nil {
		return err
	}
	drafts, err := filepath.Abs(opts.dir)
	if err != nil {
		return err
	}
	course, err := catalog.Load(lang.Locale)
	if err != nil {
		return err
	}
	s, err := training.New(drafts, course, zedOpener(opts.zed, project), lang)
	if err != nil {
		return err
	}
	defer s.Close()
	if err := s.ConfigureLanguage(opts.locale); err != nil {
		return err
	}
	initialErr := s.Open(s.State().Index)
	return ui.Run(s, initialErr)
}

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
