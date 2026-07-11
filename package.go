package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type parsedPackage struct {
	Name  string
	Files []*ast.File
}

func parseTargetPackage(cfg config) (parsedPackage, error) {
	var result parsedPackage
	fset := token.NewFileSet()
	dir := cfg.packageDir()

	packageName := ""
	if cfg.file != "" {
		file, err := parser.ParseFile(fset, cfg.file, nil, parser.PackageClauseOnly)
		if err != nil {
			return result, err
		}
		packageName = file.Name.Name
	}

	outputAbs, err := filepath.Abs(cfg.output)
	if err != nil {
		return result, err
	}

	pkgs, err := parser.ParseDir(fset, dir, func(info os.FileInfo) bool {
		name := info.Name()
		if info.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return false
		}

		path, err := filepath.Abs(filepath.Join(dir, name))
		if err == nil && samePath(path, outputAbs) {
			return false
		}
		return true
	}, parser.ParseComments)
	if err != nil {
		return result, err
	}

	if packageName != "" {
		pkg, ok := pkgs[packageName]
		if !ok {
			return result, fmt.Errorf("package %q not found in %s", packageName, dir)
		}
		return astPackageToParsed(packageName, pkg), nil
	}

	if len(pkgs) == 0 {
		return result, fmt.Errorf("no Go packages found in %s", dir)
	}
	if len(pkgs) > 1 {
		names := make([]string, 0, len(pkgs))
		for name := range pkgs {
			names = append(names, name)
		}
		sort.Strings(names)
		return result, fmt.Errorf("multiple packages found in %s: %s; pass -file to choose one", dir, strings.Join(names, ", "))
	}

	for name, pkg := range pkgs {
		return astPackageToParsed(name, pkg), nil
	}
	return result, fmt.Errorf("no Go packages found in %s", dir)
}

func astPackageToParsed(name string, pkg *ast.Package) parsedPackage {
	filenames := make([]string, 0, len(pkg.Files))
	for filename := range pkg.Files {
		filenames = append(filenames, filename)
	}
	sort.Strings(filenames)

	files := make([]*ast.File, 0, len(filenames))
	for _, filename := range filenames {
		files = append(files, pkg.Files[filename])
	}

	return parsedPackage{Name: name, Files: files}
}

func samePath(a, b string) bool {
	return strings.EqualFold(filepath.Clean(a), filepath.Clean(b))
}
