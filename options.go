package main

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"daily-vim/internal/i18n"
)

type options struct {
	dir, zed, locale, recorderApp string
	mcp                           bool
}

func optionSet(opts *options, lang i18n.Bundle) *flag.FlagSet {
	f := flag.NewFlagSet("daily-vim", flag.ContinueOnError)
	f.StringVar(&opts.dir, "dir", ".daily", lang.T("cli.dir"))
	f.StringVar(&opts.zed, "zed", "zed", lang.T("cli.zed"))
	f.StringVar(&opts.locale, "lang", "", lang.T("cli.lang"))
	f.BoolVar(&opts.mcp, "mcp", false, lang.T("cli.mcp"))
	f.StringVar(&opts.recorderApp, "recorder-app", "", lang.T("cli.recorder"))
	f.Usage = func() {
		fmt.Fprintln(f.Output(), lang.T("cli.usage"))
		f.PrintDefaults()
	}
	return f
}

func parseOptions(args []string) (options, i18n.Bundle, error) {
	var opts options
	lang, err := i18n.Load(i18n.Default)
	if err != nil {
		return opts, lang, err
	}
	// Read the requested locale before printing help or diagnostics.
	probe := optionSet(&opts, lang)
	probe.SetOutput(io.Discard)
	_ = probe.Parse(args)
	lang, err = i18n.Load(opts.locale)
	if err != nil {
		return opts, lang, err
	}
	flags := optionSet(&opts, lang)
	err = flags.Parse(args)
	if err == nil && flags.NArg() > 0 {
		err = errors.New(lang.T("cli.extra", flags.Arg(0)))
	}
	return opts, lang, err
}
