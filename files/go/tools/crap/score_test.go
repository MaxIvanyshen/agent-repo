package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"testing"
)

func TestCrapScore(t *testing.T) {
	if got := crapScore(12, 1); math.Abs(got-12) > 1e-9 {
		t.Errorf("at 100%% coverage, crap should equal complexity: got %v", got)
	}
	want := 12.0*12*1 + 12
	if got := crapScore(12, 0); math.Abs(got-want) > 1e-9 {
		t.Errorf("at 0%% coverage, crap should equal c^2+c: got %v want %v", got, want)
	}
}

func TestCoverageNeededFor(t *testing.T) {
	if _, ok := coverageNeededFor(41, CrapThreshold); ok {
		t.Error("complexity above threshold must report ok=false, not a target percentage")
	}
	needed, ok := coverageNeededFor(20, CrapThreshold)
	if !ok {
		t.Fatal("complexity below threshold must report ok=true")
	}
	if got := crapScore(20, needed); got > CrapThreshold+1e-6 {
		t.Errorf("coverage returned by coverageNeededFor should clear the threshold: crap=%v", got)
	}
}

func TestComplexityOf(t *testing.T) {
	src := `package p
func f(x int, ch chan int) int {
	if x > 0 && x < 10 {
		return 1
	}
	switch x {
	case 1:
		return 1
	default:
		return 0
	}
	select {
	case v := <-ch:
		return v
	default:
		return -1
	}
}`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "p.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	fn := file.Decls[0].(*ast.FuncDecl)
	// base 1 + if(1) + &&(1) + case1(1) + select-case(1) = 5; both defaults excluded
	if got := complexityOf(fn.Body); got != 5 {
		t.Errorf("complexityOf = %d, want 5", got)
	}
}

func TestCoverageFor(t *testing.T) {
	fn := FuncInfo{BodyStart: 10, BodyEnd: 20}
	blocks := []Block{
		{StartLine: 10, EndLine: 12, NumStmt: 2, Count: 1}, // inside, covered
		{StartLine: 15, EndLine: 15, NumStmt: 1, Count: 0}, // inside, uncovered
		{StartLine: 25, EndLine: 26, NumStmt: 3, Count: 1}, // outside, ignored
	}
	covered, total, matched := coverageFor(blocks, fn)
	if !matched || total != 3 || covered != 2 {
		t.Errorf("coverageFor = covered=%d total=%d matched=%v, want 2/3/true", covered, total, matched)
	}
}
