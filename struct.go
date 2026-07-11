package main

import (
	"go/ast"
	"go/token"
	"sort"
)

type structInfo struct {
	Name       string
	Fields     []fieldInfo
	References []string
}

type fieldInfo struct {
	Name string
}

func findStructs(files []*ast.File) map[string]structInfo {
	structs := make(map[string]structInfo)
	for _, file := range files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.TYPE {
				continue
			}

			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}

				structType, ok := typeSpec.Type.(*ast.StructType)
				if !ok {
					continue
				}

				structs[typeSpec.Name.Name] = structInfo{
					Name:       typeSpec.Name.Name,
					Fields:     collectFields(structType),
					References: collectStructReferences(structType),
				}
			}
		}
	}
	return structs
}

func selectStructs(all map[string]structInfo, typeName string) []structInfo {
	if typeName == "" {
		names := make([]string, 0, len(all))
		for name := range all {
			names = append(names, name)
		}
		sort.Strings(names)

		selected := make([]structInfo, 0, len(names))
		for _, name := range names {
			selected = append(selected, all[name])
		}
		return selected
	}

	if _, ok := all[typeName]; !ok {
		return nil
	}

	seen := make(map[string]bool)
	queue := []string{typeName}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if seen[name] {
			continue
		}
		seen[name] = true

		for _, ref := range all[name].References {
			if _, ok := all[ref]; ok && !seen[ref] {
				queue = append(queue, ref)
			}
		}
	}

	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)

	selected := make([]structInfo, 0, len(names))
	for _, name := range names {
		selected = append(selected, all[name])
	}
	return selected
}

func collectFields(structType *ast.StructType) []fieldInfo {
	var fields []fieldInfo
	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 {
			name := embeddedFieldName(field.Type)
			if name != "" && name != "_" {
				fields = append(fields, fieldInfo{Name: name})
			}
			continue
		}

		for _, name := range field.Names {
			if name.Name == "_" {
				continue
			}
			fields = append(fields, fieldInfo{Name: name.Name})
		}
	}
	return fields
}

func collectStructReferences(structType *ast.StructType) []string {
	seen := make(map[string]bool)
	var refs []string
	for _, field := range structType.Fields.List {
		for _, name := range referencedTypeNames(field.Type) {
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			refs = append(refs, name)
		}
	}
	return refs
}

func referencedTypeNames(expr ast.Expr) []string {
	switch t := expr.(type) {
	case *ast.Ident:
		return []string{t.Name}
	case *ast.StarExpr:
		return referencedTypeNames(t.X)
	case *ast.ArrayType:
		return referencedTypeNames(t.Elt)
	case *ast.MapType:
		return append(referencedTypeNames(t.Key), referencedTypeNames(t.Value)...)
	case *ast.ChanType:
		return referencedTypeNames(t.Value)
	}
	return nil
}

func embeddedFieldName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.StarExpr:
		return embeddedFieldName(t.X)
	}
	return ""
}
