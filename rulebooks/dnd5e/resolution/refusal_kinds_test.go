// Copyright (C) 2026 Kirk Diggler
// SPDX-License-Identifier: GPL-3.0-or-later

package resolution

import (
	"go/ast"
	"go/parser"
	"go/token"
	"testing"

	"github.com/stretchr/testify/require"
)

// Door: RefusalKinds, the closed set a host pins its own list against. It
// holds every RefusalKind constant this package declares, each once: a
// kind added without it turns this red, and so does one listed that is
// not declared.
func TestRefusalKindsHoldsEveryDeclaredKind(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "courier_pause.go", nil, 0)
	require.NoError(t, err)
	var declared []RefusalKind
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.CONST {
			continue
		}
		for _, spec := range gen.Specs {
			value := spec.(*ast.ValueSpec)
			if id, ok := value.Type.(*ast.Ident); !ok || id.Name != "RefusalKind" {
				continue
			}
			for _, name := range value.Names {
				declared = append(declared, map[string]RefusalKind{
					"RefusedConflict": RefusedConflict, "RefusedNoNumber": RefusedNoNumber,
					"RefusedCannotAnswer": RefusedCannotAnswer,
				}[name.Name])
				require.NotEmpty(t, declared[len(declared)-1], "%s is a kind this test does not know: add it here and to RefusalKinds", name.Name)
			}
		}
	}
	require.Equal(t, declared, RefusalKinds())
}
