package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"daily-vim/internal/assistant"
	"daily-vim/internal/catalog"
	"daily-vim/internal/recording"
	"daily-vim/internal/training"
	"daily-vim/internal/ui"
	"daily-vim/internal/vimmcp"
	"daily-vim/internal/zedkeys"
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
	if opts.mcp {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
		defer cancel()
		return vimmcp.Run(ctx, drafts, os.Stdin, os.Stdout)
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
	coach := assistant.New(s, zedkeys.LoadUser())
	helper := opts.recorderApp
	if helper == "" {
		helper = filepath.Join(project, ".daily", "bin", "Daily Vim Recorder.app")
	}
	coach.Recorder = recording.NewManager(drafts, helper)
	bridge, err := assistant.Listen(drafts, coach.SessionID)
	if err != nil {
		return err
	}
	initialErr := s.Open(s.State().Index)
	err = ui.Run(s, initialErr, coach, bridge)
	return errors.Join(err, coach.Recorder.Close(), bridge.Close())
}

func main() {
	if err := run(os.Args[1:]); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
