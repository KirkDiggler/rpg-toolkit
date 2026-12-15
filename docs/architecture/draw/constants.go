package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

// readConstants returns the source-spelled underlying type and constants from
// the declaring package in file order. The drawing controls display order.
func (ref typeRef) readConstants(repo fs.FS) (string, []sourceField, error) {
	entries, err := fs.ReadDir(repo, ref.dir)
	if err != nil {
		return "", nil, fmt.Errorf("type %s: cannot read source directory %q; no constants to list: %w", ref, ref.dir, err)
	}
	underlying := ""
	constants := []sourceField{}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		filename := path.Join(ref.dir, name)
		data, err := fs.ReadFile(repo, filename)
		if err != nil {
			return "", nil, fmt.Errorf("read source for type %s: %w", ref, err)
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filename, data, parser.SkipObjectResolution)
		if err != nil {
			return "", nil, fmt.Errorf("parse source for type %s: %w", ref, err)
		}
		positions := fset.File(file.Pos())
		text := func(expr ast.Expr) string {
			return string(data[positions.Offset(expr.Pos()):positions.Offset(expr.End())])
		}
		if spec := findType(file, ref.name); spec != nil {
			switch spec.Type.(type) {
			case *ast.StructType, *ast.InterfaceType:
				return "", nil, fmt.Errorf("type %s is a struct or interface; use a type box", ref)
			}
			underlying = text(spec.Type)
		}
		constants = appendConstants(constants, file, ref.name, text)
	}
	if underlying == "" {
		return "", nil, fmt.Errorf("type %s not found; no constants to list", ref)
	}
	return underlying, constants, nil
}

func appendConstants(constants []sourceField, file *ast.File, target string, text func(ast.Expr) string) []sourceField {
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.CONST {
			continue
		}
		typed := false
		for _, spec := range group.Specs {
			v, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			if v.Type != nil || len(v.Values) != 0 {
				ident, ok := ast.Unparen(v.Type).(*ast.Ident)
				typed = ok && ident.Name == target
			}
			if !typed {
				continue
			}
			for i, name := range v.Names {
				value := ""
				if i < len(v.Values) {
					value = text(v.Values[i])
				}
				constants = append(constants, sourceField{name.Name, value})
			}
		}
	}
	return constants
}
