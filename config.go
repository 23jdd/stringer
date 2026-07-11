package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	modeStruct = "struct"
	modeConst  = "const"
)

type config struct {
	mode     string
	file     string
	dir      string
	typeName string
	output   string
}

func parseConfig(args []string) (config, error) {
	var cfg config
	fs := flag.NewFlagSet("stringer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.StringVar(&cfg.mode, "mode", modeStruct, "generation mode: struct or const")
	fs.StringVar(&cfg.file, "file", "", "Go source file; its package directory is parsed")
	fs.StringVar(&cfg.dir, "dir", "", "Go package directory to parse; defaults to the directory of -file or .")
	fs.StringVar(&cfg.typeName, "type", "", "target type; empty means all supported types in the package")
	fs.StringVar(&cfg.output, "output", "", "output file; default is <input>_string.go or stringer_string.go")

	if err := fs.Parse(args); err != nil {
		return cfg, err
	}
	if cfg.mode != modeStruct && cfg.mode != modeConst {
		return cfg, fmt.Errorf("unsupported mode %q; use %q or %q", cfg.mode, modeStruct, modeConst)
	}
	if cfg.file == "" && cfg.dir == "" {
		cfg.dir = "."
	}
	return cfg, nil
}

func (cfg config) packageDir() string {
	if cfg.dir != "" {
		return cfg.dir
	}
	if cfg.file != "" {
		dir := filepath.Dir(cfg.file)
		if dir != "" {
			return dir
		}
	}
	return "."
}

func defaultOutputName(cfg config) string {
	if cfg.file != "" {
		ext := filepath.Ext(cfg.file)
		base := strings.TrimSuffix(cfg.file, ext)
		return base + "_string.go"
	}

	name := "stringer_string.go"
	if cfg.typeName != "" {
		name = strings.ToLower(cfg.typeName) + "_string.go"
	}
	return filepath.Join(cfg.packageDir(), name)
}
