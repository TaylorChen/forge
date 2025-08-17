package enums

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Generate scans Go const blocks and emits a simple enums.go with string maps.
func Generate(srcPath, outDir, baseName, pkg string) error {
	fset := token.NewFileSet()
	values := map[string][]string{}
	addFile := func(path string) error {
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return nil
		}
		ast.Inspect(f, func(n ast.Node) bool {
			gd, ok := n.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				return true
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				tname := ""
				if vs.Type != nil {
					if ident, ok := vs.Type.(*ast.Ident); ok {
						tname = ident.Name
					}
				}
				for _, name := range vs.Names {
					if tname == "" {
						tname = "Const"
					}
					values[tname] = append(values[tname], name.Name)
				}
			}
			return true
		})
		return nil
	}
	info, err := os.Stat(srcPath)
	if err != nil {
		return err
	}
	if info.IsDir() {
		filepath.WalkDir(srcPath, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			_ = addFile(path)
			return nil
		})
	} else {
		_ = addFile(srcPath)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	var b strings.Builder
	b.WriteString("package " + pkg + "\n\n")
	for t, vs := range values {
		b.WriteString("var " + t + "Values = []string{" + strings.Join(vs, ", ") + "}\n")
	}
	return os.WriteFile(filepath.Join(outDir, baseName+".go"), []byte(b.String()), 0o644)
}
