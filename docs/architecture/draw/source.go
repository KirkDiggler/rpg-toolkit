package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path"
	"strings"
)

type typeRef struct{ dir, name string }
type sourceField struct{ name, text string }

func (ref typeRef) String() string { return ref.dir + "." + ref.name }

func (ref typeRef) read(repo fs.FS) ([]sourceField, error) {
	entries, err := fs.ReadDir(repo, ref.dir)
	if err != nil {
		return nil, fmt.Errorf("type %s: cannot read source directory %q; no fields to list: %w", ref, ref.dir, err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		filename := path.Join(ref.dir, name)
		src, err := fs.ReadFile(repo, filename)
		if err != nil {
			return nil, fmt.Errorf("read source for type %s: %w", ref, err)
		}
		file, err := parser.ParseFile(token.NewFileSet(), filename, src, parser.SkipObjectResolution)
		if err != nil {
			return nil, fmt.Errorf("parse source for type %s: %w", ref, err)
		}
		if spec := findType(file, ref.name); spec != nil {
			return ref.fields(spec.Type)
		}
	}
	return nil, fmt.Errorf("type %s not found; no fields to list", ref)
}

func findType(file *ast.File, name string) *ast.TypeSpec {
	for _, decl := range file.Decls {
		group, ok := decl.(*ast.GenDecl)
		if !ok || group.Tok != token.TYPE {
			continue
		}
		for _, spec := range group.Specs {
			if candidate, ok := spec.(*ast.TypeSpec); ok && candidate.Name.Name == name {
				return candidate
			}
		}
	}
	return nil
}

func (ref typeRef) fields(expr ast.Expr) ([]sourceField, error) {
	var list *ast.FieldList
	interfaceMethods := false
	switch typ := expr.(type) {
	case *ast.StructType:
		list = typ.Fields
	case *ast.InterfaceType:
		list = typ.Methods
		interfaceMethods = true
	default:
		return nil, fmt.Errorf("type %s is not a struct or interface; no fields to list", ref)
	}

	fields := make([]sourceField, 0, len(list.List))
	for _, field := range list.List {
		var text strings.Builder
		if err := printer.Fprint(&text, token.NewFileSet(), field.Type); err != nil {
			return nil, fmt.Errorf("print field type in %s: %w", ref, err)
		}
		if len(field.Names) == 0 {
			if name := embeddedName(field.Type); name != "" {
				fields = append(fields, sourceField{name, text.String()})
			}
			continue
		}
		value := text.String()
		if interfaceMethods {
			value = strings.TrimPrefix(value, "func")
		}
		for _, name := range field.Names {
			fields = append(fields, sourceField{name.Name, value})
		}
	}
	return fields, nil
}

func embeddedName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.SelectorExpr:
		return expr.Sel.Name
	case *ast.StarExpr:
		return embeddedName(expr.X)
	case *ast.IndexExpr:
		return embeddedName(expr.X)
	case *ast.IndexListExpr:
		return embeddedName(expr.X)
	default:
		return ""
	}
}

func (ref typeRef) field(fields []sourceField, wanted string) (string, error) {
	return ref.lookup(fields, wanted, "field")
}

func (ref typeRef) lookup(fields []sourceField, wanted, kind string) (string, error) {
	for _, field := range fields {
		if field.name == wanted {
			return field.text, nil
		}
	}
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		names = append(names, field.name)
	}
	current := "(none)"
	if len(names) > 0 {
		current = strings.Join(names, ", ")
	}
	return "", fmt.Errorf("type %s has no %s %q; current %ss: %s", ref, kind, wanted, kind, current)
}
