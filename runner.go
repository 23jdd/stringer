package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

func run(args []string) error {
	cfg, err := parseConfig(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}

	if cfg.output == "" {
		cfg.output = defaultOutputName(cfg)
	}

	pkg, err := parseTargetPackage(cfg)
	if err != nil {
		return err
	}

	existing := findStringMethods(pkg.Files)

	var generated []byte
	switch cfg.mode {
	case modeStruct:
		generated, err = runStructMode(pkg, cfg, existing)
	case modeConst:
		generated, err = runConstMode(pkg, cfg, existing)
	default:
		return fmt.Errorf("unsupported mode %q; use %q or %q", cfg.mode, modeStruct, modeConst)
	}
	if err != nil {
		return err
	}

	return os.WriteFile(cfg.output, generated, 0o644)
}

func runStructMode(pkg parsedPackage, cfg config, existing map[string]bool) ([]byte, error) {
	structs := selectStructs(findStructs(pkg.Files), cfg.typeName)
	if len(structs) == 0 {
		if cfg.typeName != "" {
			return nil, fmt.Errorf("struct type %q not found in %s", cfg.typeName, cfg.packageDir())
		}
		return nil, fmt.Errorf("no struct types found in %s", cfg.packageDir())
	}

	filtered := make([]structInfo, 0, len(structs))
	for _, s := range structs {
		if !existing[s.Name] {
			filtered = append(filtered, s)
		}
	}
	if len(filtered) == 0 {
		return nil, errors.New("all selected structs already have String methods")
	}

	return generateStructStringMethods(pkg.Name, filtered)
}

func runConstMode(pkg parsedPackage, cfg config, existing map[string]bool) ([]byte, error) {
	consts := selectConsts(findConsts(pkg.Files), cfg.typeName)
	if len(consts) == 0 {
		if cfg.typeName != "" {
			return nil, fmt.Errorf("typed constants for %q not found in %s", cfg.typeName, cfg.packageDir())
		}
		return nil, fmt.Errorf("no typed constants found in %s", cfg.packageDir())
	}

	typeKinds := findTypeKinds(pkg.Files)
	filtered := make([]constInfo, 0, len(consts))
	for _, c := range consts {
		if !existing[c.TypeName] {
			filtered = append(filtered, c)
		}
	}
	if len(filtered) == 0 {
		return nil, errors.New("all selected const types already have String methods")
	}

	return generateConstStringMethods(pkg.Name, filtered, typeKinds)
}
