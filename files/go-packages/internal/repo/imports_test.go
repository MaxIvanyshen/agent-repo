// Package repo checks that imports match the package table in docs/architecture.md.
package repo

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	root   = "../.."
	module = "<<FILL: module path from go.mod>>"
)

var (
	row  = regexp.MustCompile("(?m)^\\| `((?:internal|cmd)/[a-z-]+)` \\|[^|]*\\| ([^|]*) \\|$")
	name = regexp.MustCompile("`(?:internal/)?([a-z]+)`")
)

// violation says why a package may not import path, or "" when it may.
// may is the "May import" cell of the package table in docs/architecture.md.
func violation(may, path string) string {
	if may == "all of them" {
		return ""
	}
	// Everything in this module counts, so tools/ or cmd/ cannot be a way around.
	// A subpackage follows its parent: ai also allows ai/prompt.
	if rest, ok := strings.CutPrefix(path, module+"/"); ok {
		pkg, _, _ := strings.Cut(strings.TrimPrefix(rest, "internal/"), "/")
		for _, m := range name.FindAllStringSubmatch(may, -1) {
			if m[1] == pkg {
				return ""
			}
		}
		return "the table does not allow it"
	}
	if strings.HasPrefix(may, "standard library only") && strings.Contains(strings.Split(path, "/")[0], ".") {
		return "the table allows the standard library only"
	}
	return ""
}

func TestViolation(t *testing.T) {
	for _, c := range []struct {
		may, path string
		ok        bool
	}{
		{"`access`, `files`", module + "/internal/files", true},
		{"`access`, `files`", module + "/internal/ai", false},
		{"`access`, `ai`", module + "/internal/ai/prompt", true},
		{"`access`", module + "/tools/x", false},
		{"`access`", module + "/cmd/app/wire", false},
		{"standard library only", module + "/tools/x", false},
		{"`access`", "github.com/jackc/pgx/v5", true},
		{"standard library only", "go/token", true},
		{"standard library only", "github.com/jackc/pgx/v5", false},
		{"standard library only", module + "/internal/access", false},
		{"all of them", module + "/internal/ai", true},
	} {
		if got := violation(c.may, c.path); (got == "") != c.ok {
			t.Errorf("violation(%q, %q) = %q, want allowed %v", c.may, c.path, got, c.ok)
		}
	}
}

func TestImportsMatchArchitecture(t *testing.T) {
	table := map[string]string{}
	for _, m := range row.FindAllStringSubmatch(read(t, "docs/architecture.md"), -1) {
		table[m[1]] = m[2]
	}
	if len(table) == 0 {
		t.Fatal("package table not found in docs/architecture.md")
	}
	for _, f := range files(t, ".go") {
		if strings.HasSuffix(f, "_test.go") || strings.HasPrefix(f, "tools/") {
			continue
		}
		// Subpackages follow the rule of their parent, such as internal/web/api.
		parts := strings.Split(f, "/")
		pkg := strings.Join(parts[:min(2, len(parts)-1)], "/")
		may, ok := table[pkg]
		if !ok {
			t.Errorf("%s: package %q is not in the table in docs/architecture.md, add it there first", f, pkg)
			continue
		}
		src, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, f), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imp := range src.Imports {
			path := strings.Trim(imp.Path.Value, "\"`")
			if path == module+"/"+pkg || strings.HasPrefix(path, module+"/"+pkg+"/") {
				continue
			}
			if why := violation(may, path); why != "" {
				t.Errorf("%s imports %s: %s (docs/architecture.md, Packages)", f, path, why)
			}
		}
	}
}

func files(t *testing.T, ext string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && slices.Contains([]string{".git", "node_modules", "worktrees"}, d.Name()) {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.HasSuffix(path, ext) {
			rel, err := filepath.Rel(root, path)
			found = append(found, filepath.ToSlash(rel))
			return err
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func read(t *testing.T, path string) string {
	t.Helper()
	b, err := fs.ReadFile(os.DirFS(root), path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
