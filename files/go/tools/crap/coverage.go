package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Block is one line of a `go test -coverprofile` profile: a statement block
// and how many times it ran.
type Block struct {
	StartLine int
	EndLine   int
	NumStmt   int
	Count     int
}

// parseCoverage reads a go cover profile into per-file statement blocks,
// keyed by the file's full module import path (e.g.
// "github.com/org/repo/pkg/file.go"), matching what the profile itself uses.
func parseCoverage(path string) (map[string][]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	byFile := map[string][]Block{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "mode:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) != 3 {
			continue
		}
		// fields[0] is "file:startLine.startCol,endLine.endCol". Go import
		// paths never contain ':', so splitting on the first one is safe.
		loc := strings.SplitN(fields[0], ":", 2)
		if len(loc) != 2 {
			continue
		}
		rng := strings.SplitN(loc[1], ",", 2)
		if len(rng) != 2 {
			continue
		}
		startLine, ok1 := firstIntBeforeDot(rng[0])
		endLine, ok2 := firstIntBeforeDot(rng[1])
		if !ok1 || !ok2 {
			continue
		}
		numStmt, err1 := strconv.Atoi(fields[1])
		count, err2 := strconv.Atoi(fields[2])
		if err1 != nil || err2 != nil {
			continue
		}
		file := loc[0]
		byFile[file] = append(byFile[file], Block{startLine, endLine, numStmt, count})
	}
	return byFile, sc.Err()
}

func firstIntBeforeDot(s string) (int, bool) {
	dot := strings.IndexByte(s, '.')
	if dot < 0 {
		return 0, false
	}
	n, err := strconv.Atoi(s[:dot])
	return n, err == nil
}

// coverageFor sums statement counts for blocks whose start line falls inside
// fn's body span. Blocks never straddle function boundaries, so this is an
// exact join, not a heuristic.
func coverageFor(blocks []Block, fn FuncInfo) (covered, total int, matched bool) {
	for _, b := range blocks {
		if b.StartLine < fn.BodyStart || b.StartLine > fn.BodyEnd {
			continue
		}
		matched = true
		total += b.NumStmt
		if b.Count > 0 {
			covered += b.NumStmt
		}
	}
	return covered, total, matched
}

// parseDead reads the plain-text output of `deadcode` (no flags: one
// "file:line:col: unreachable func: Name" line per dead function) into a set
// of "file:line" keys.
func parseDead(path string) (map[string]bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	dead := map[string]bool{}
	sc := bufio.NewScanner(f)
	marker := ": unreachable func:"
	for sc.Scan() {
		line := sc.Text()
		idx := strings.Index(line, marker)
		if idx < 0 {
			continue
		}
		loc := strings.SplitN(line[:idx], ":", 3)
		if len(loc) < 2 {
			continue
		}
		dead[fmt.Sprintf("%s:%s", loc[0], loc[1])] = true
	}
	return dead, sc.Err()
}
