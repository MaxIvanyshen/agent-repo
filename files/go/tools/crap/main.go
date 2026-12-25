// Command auditcrap ranks Go functions by CRAP score (complexity² ×
// (1-coverage)³ + complexity). Exits 1 if any
// function is over the threshold. This file is the CLI glue only.
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	coveragePath := flag.String("coverage", "cover.out", "go test -coverprofile output")
	deadPath := flag.String("dead", "", "plain-text output of `deadcode` (optional; skips unreachable functions)")
	top := flag.Int("top", 40, "max entries to print")
	flag.Parse()

	targets := flag.Args()
	if len(targets) == 0 {
		targets = []string{"."}
	}

	coverage, err := parseCoverage(*coveragePath)
	must(err)

	dead := map[string]bool{}
	if *deadPath != "" {
		dead, err = parseDead(*deadPath)
		must(err)
	}

	root, err := os.Getwd()
	must(err)
	module := moduleName(root)

	files, err := collectGoFiles(targets)
	must(err)

	toModuleFile := func(path string) string {
		relPath, err := filepath.Rel(root, path)
		if err != nil {
			relPath = path
		}
		return module + "/" + filepath.ToSlash(relPath)
	}

	report, err := buildReport(files, toModuleFile, coverage, dead)
	must(err)

	warnAbsentCoverage(report, len(files))
	warnDrift(files, *coveragePath)

	fmt.Print(formatReport(report, *top, module+"/"))
	// Entries are sorted worst first, so the first one decides the gate.
	if len(report.Entries) > 0 && report.Entries[0].Crap > CrapThreshold {
		os.Exit(1)
	}
}

func warnAbsentCoverage(r Report, totalFiles int) {
	if totalFiles == 0 || float64(r.UncoveredFiles)/float64(totalFiles) <= 0.25 {
		return
	}
	fmt.Fprintf(os.Stderr,
		"\nWARNING: %d of %d files are absent from the coverage profile.\n"+
			"That usually means it's a stale partial from a scoped `go test` run, not a\n"+
			"full-package result — every absent file scores 0%% and sorts to the top.\n"+
			"Point a scoped run at its own -coverprofile, or regenerate with the full set.\n\n",
		r.UncoveredFiles, totalFiles)
}

func warnDrift(files []string, coveragePath string) {
	covMtime := mtime(coveragePath)
	var drifted []string
	for _, f := range files {
		if mtime(f) > covMtime {
			drifted = append(drifted, f)
		}
	}
	if len(drifted) == 0 {
		return
	}
	fmt.Fprintf(os.Stderr,
		"\nWARNING: %d source files changed after %s was written. Their line\n"+
			"numbers have drifted from the profile, so coverage joins against the wrong\n"+
			"function and well-covered code can report 0%%. Regenerate with:\n"+
			"  go test -coverprofile=%s ./...\n",
		len(drifted), coveragePath, coveragePath)
	for i, f := range drifted {
		if i >= 5 {
			fmt.Fprintf(os.Stderr, "  … %d more\n", len(drifted)-5)
			break
		}
		fmt.Fprintf(os.Stderr, "  %s\n", f)
	}
}

func collectGoFiles(targets []string) ([]string, error) {
	var out []string
	for _, target := range targets {
		err := filepath.Walk(target, func(path string, info os.FileInfo, err error) error {
			if err != nil || info.IsDir() {
				return err
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			if isGenerated(path) {
				return nil
			}
			out = append(out, path)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}

func isGenerated(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	head := data
	if len(head) > 4096 {
		head = head[:4096]
	}
	return strings.Contains(string(head), "Code generated") && strings.Contains(string(head), "DO NOT EDIT")
}

func mtime(path string) int64 {
	info, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return info.ModTime().UnixNano()
}

// moduleName reads go.mod directly rather than shelling out to `go list -m`:
// inside a go.work workspace, `go list -m` prints every workspace module, one
// per line, silently corrupting a naive single-line read.
func moduleName(root string) string {
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	must(err)
	for _, line := range strings.Split(string(data), "\n") {
		if after, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.TrimSpace(after)
		}
	}
	must(fmt.Errorf("no module directive in %s/go.mod", root))
	return ""
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "auditcrap:", err)
		os.Exit(1)
	}
}
