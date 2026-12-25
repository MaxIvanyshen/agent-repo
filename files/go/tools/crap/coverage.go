package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Block struct {
	StartLine int
	EndLine   int
	NumStmt   int
	Count     int
}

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
		// why: fields[0] is "file:startLine.startCol,endLine.endCol"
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

// why: comparing start lines is exact, because blocks never straddle functions.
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
