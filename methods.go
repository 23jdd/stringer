package main

import (
	"go/ast"
	"strings"
)

func findStringMethods(files []*ast.File) map[string]bool {
	methods := make(map[string]bool)
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "String" {
				continue
			}
			if len(fn.Type.Params.List) != 0 || len(fn.Type.Results.List) != 1 {
				continue
			}
			result, ok := fn.Type.Results.List[0].Type.(*ast.Ident)
			if !ok || result.Name != "string" {
				continue
			}
			for _, recv := range fn.Recv.List {
				if name := receiverTypeName(recv.Type); name != "" {
					methods[name] = true
				}
			}
		}
	}
	return methods
}

func receiverTypeName(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return receiverTypeName(t.X)
	}
	return ""
}

func receiverName(typeName string) string {
	for _, r := range typeName {
		return strings.ToLower(string(r))
	}
	return "v"
}
