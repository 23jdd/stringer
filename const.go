package main

import (
	"go/ast"
	"go/token"
)

type constInfo struct {
	TypeName string
	Names    []string
}

func findConsts(files []*ast.File) []constInfo {
	constsByType := make(map[string][]string)
	var typeOrder []string

	for _, file := range files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok || genDecl.Tok != token.CONST {
				continue
			}

			previousType := ""
			for _, spec := range genDecl.Specs {
				valueSpec, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}

				currentType := ""
				if valueSpec.Type != nil {
					currentType = simpleTypeName(valueSpec.Type)
					previousType = currentType
				} else if len(valueSpec.Values) == 0 {
					currentType = previousType
				} else {
					previousType = ""
				}

				if currentType == "" {
					continue
				}

				if _, ok := constsByType[currentType]; !ok {
					typeOrder = append(typeOrder, currentType)
				}
				for _, name := range valueSpec.Names {
					if name.Name != "_" {
						constsByType[currentType] = append(constsByType[currentType], name.Name)
					}
				}
			}
		}
	}

	result := make([]constInfo, 0, len(typeOrder))
	for _, typeName := range typeOrder {
		result = append(result, constInfo{TypeName: typeName, Names: uniqueStrings(constsByType[typeName])})
	}
	return result
}

func selectConsts(all []constInfo, typeName string) []constInfo {
	if typeName == "" {
		return all
	}
	for _, c := range all {
		if c.TypeName == typeName {
			return []constInfo{c}
		}
	}
	return nil
}

func simpleTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return simpleTypeName(t.X)
	}
	return ""
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]bool)
	result := make([]string, 0, len(values))
	for _, value := range values {
		if !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	return result
}

func findTypeKinds(files []*ast.File) map[string]string {
	raw := make(map[string]string)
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
				if ident, ok := typeSpec.Type.(*ast.Ident); ok {
					raw[typeSpec.Name.Name] = ident.Name
				}
			}
		}
	}

	resolved := make(map[string]string)
	for name := range raw {
		resolved[name] = resolveKind(name, raw, make(map[string]bool))
	}
	return resolved
}

func resolveKind(name string, raw map[string]string, seen map[string]bool) string {
	if seen[name] {
		return "int"
	}
	seen[name] = true

	base, ok := raw[name]
	if !ok {
		base = name
	}
	if kind := basicKind(base); kind != "" {
		return kind
	}
	return resolveKind(base, raw, seen)
}

func basicKind(name string) string {
	switch name {
	case "string":
		return "string"
	case "bool":
		return "bool"
	case "float32", "float64":
		return "float"
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune":
		return "int"
	}
	return ""
}
