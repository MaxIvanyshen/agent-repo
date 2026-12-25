package main

import (
	"fmt"
	"sort"
	"strings"
)

type Entry struct {
	File       string
	Line       int
	Name       string
	Complexity int
	Coverage   float64
	Crap       float64
}

type Report struct {
	Entries        []Entry
	UncoveredFiles int
	Unmatched      int
	SkippedDead    int
}

func buildReport(files []string, moduleFile func(string) string, coverage map[string][]Block, dead map[string]bool) (Report, error) {
	var report Report
	for _, file := range files {
		fns, err := indexFile(file)
		if err != nil {
			return Report{}, fmt.Errorf("%s: %w", file, err)
		}
		key := moduleFile(file)
		blocks, haveCoverage := coverage[key]
		if !haveCoverage {
			report.UncoveredFiles++
		}
		for _, fn := range fns {
			if dead[fmt.Sprintf("%s:%d", file, fn.DeclLine)] {
				report.SkippedDead++
				continue
			}
			covered, total, matched := coverageFor(blocks, fn)
			if haveCoverage && !matched {
				report.Unmatched++
			}
			cov := 0.0
			if total > 0 {
				cov = float64(covered) / float64(total)
			}
			report.Entries = append(report.Entries, Entry{
				File: key, Line: fn.DeclLine, Name: fn.Name,
				Complexity: fn.Complexity, Coverage: cov,
				Crap: crapScore(fn.Complexity, cov),
			})
		}
	}
	sort.Slice(report.Entries, func(i, j int) bool {
		a, b := report.Entries[i], report.Entries[j]
		if a.Crap != b.Crap {
			return a.Crap > b.Crap
		}
		return a.Complexity > b.Complexity
	})
	return report, nil
}

func formatReport(r Report, top int, root string) string {
	var failing []Entry
	for _, e := range r.Entries {
		if e.Crap > CrapThreshold {
			failing = append(failing, e)
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "CRAP audit — %d functions scored, %d over %.0f (%d files absent from coverage, %d unmatched, %d skipped as unreachable)\n",
		len(r.Entries), len(failing), CrapThreshold, r.UncoveredFiles, r.Unmatched, r.SkippedDead)

	if len(failing) == 0 {
		b.WriteString("No function exceeds the threshold.\n")
		return b.String()
	}

	b.WriteString("\n")
	fmt.Fprintf(&b, "%6s  %6s  %6s  %-40s  LOCATION\n", "CRAP", "CPLX", "COV", "FUNCTION")

	shown := failing
	if len(shown) > top {
		shown = shown[:top]
	}
	for _, e := range shown {
		target := " (complexity alone exceeds the threshold)"
		if needed, ok := coverageNeededFor(e.Complexity, CrapThreshold); ok {
			target = fmt.Sprintf(" (needs %.0f%%)", needed*100)
		}
		file := strings.TrimPrefix(e.File, root)
		fmt.Fprintf(&b, "%6.0f  %6d  %5.0f%%  %-40s  %s:%d%s\n",
			e.Crap, e.Complexity, e.Coverage*100, e.Name, file, e.Line, target)
	}
	if len(failing) > top {
		fmt.Fprintf(&b, "… %d more over the threshold\n", len(failing)-top)
	}
	return b.String()
}
