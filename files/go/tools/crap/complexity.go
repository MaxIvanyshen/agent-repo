package main

import (
	"go/ast"
	"go/parser"
	"go/token"
)

// FuncInfo is one scored function: its complexity and the line span coverage
// blocks must fall inside to count toward it.
type FuncInfo struct {
	File       string
	Name       string
	DeclLine   int
	BodyStart  int
	BodyEnd    int
	Complexity int
}

func indexFile(path string) ([]FuncInfo, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		return nil, err
	}
	var out []FuncInfo
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		out = append(out, FuncInfo{
			File:       path,
			Name:       funcName(fn),
			DeclLine:   fset.Position(fn.Pos()).Line,
			BodyStart:  fset.Position(fn.Body.Lbrace).Line,
			BodyEnd:    fset.Position(fn.Body.Rbrace).Line,
			Complexity: complexityOf(fn.Body),
		})
	}
	return out, nil
}

func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	switch t := fn.Recv.List[0].Type.(type) {
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return "(*" + id.Name + ")." + fn.Name.Name
		}
	case *ast.Ident:
		return t.Name + "." + fn.Name.Name
	}
	return fn.Name.Name
}

// complexityOf matches gocyclo's counting rules exactly (verified against
// golangci-lint's gocyclo linter): +1 per IfStmt/ForStmt/RangeStmt, +1 per
// non-default CaseClause/CommClause, +1 per && or || operator.
func complexityOf(body *ast.BlockStmt) int {
	c := 1
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt:
			c++
		case *ast.ForStmt:
			c++
		case *ast.RangeStmt:
			c++
		case *ast.CaseClause:
			if x.List != nil {
				c++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				c++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				c++
			}
		}
		return true
	})
	return c
}
