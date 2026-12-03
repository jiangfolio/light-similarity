package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/lang"
)

func testdata(t *testing.T, elems ...string) string {
	t.Helper()
	root := filepath.Join("..", "testdata")
	p := filepath.Join(append([]string{root}, elems...)...)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing testdata %s: %v", p, err)
	}
	return p
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestJavaCloneHighSimilarity(t *testing.T) {
	eng := compare.NewEngine(lang.Default())
	orig := testdata(t, "java", "orig", "Main.java")
	clone := testdata(t, "java", "clone", "Main.java")
	unrel := testdata(t, "java", "unrelated", "Hello.java")
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "orig", Files: []compare.FileInput{{Path: orig, Content: read(t, orig)}}},
		{ID: "clone", Files: []compare.FileInput{{Path: clone, Content: read(t, clone)}}},
		{ID: "unrel", Files: []compare.FileInput{{Path: unrel, Content: read(t, unrel)}}},
	}, compare.EngineOptions{
		Language: "java", MinMatch: 8, Threshold: 0.2, TopK: 10, MaxConcurrent: 4,
	})
	var oc, ou float64
	for _, p := range res.Pairs {
		if (p.A == "orig" && p.B == "clone") || (p.A == "clone" && p.B == "orig") {
			oc = p.Similarity
		}
		if (p.A == "orig" && p.B == "unrel") || (p.A == "unrel" && p.B == "orig") {
			ou = p.Similarity
		}
	}
	if oc < 0.6 {
		t.Fatalf("orig-clone sim=%v too low; pairs=%+v", oc, res.Pairs)
	}
	if ou > oc {
		t.Fatalf("unrelated (%v) should be below clone (%v)", ou, oc)
	}
}

func TestPythonClone(t *testing.T) {
	eng := compare.NewEngine(lang.Default())
	a := testdata(t, "python", "orig", "a.py")
	b := testdata(t, "python", "clone", "b.py")
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: a, Content: read(t, a)}}},
		{ID: "b", Files: []compare.FileInput{{Path: b, Content: read(t, b)}}},
	}, compare.EngineOptions{Language: "python", MinMatch: 8, Threshold: 0.2, TopK: 5})
	if len(res.Pairs) == 0 || res.Pairs[0].Similarity < 0.6 {
		t.Fatalf("python clone sim low: %+v", res)
	}
}

func TestGoClone(t *testing.T) {
	eng := compare.NewEngine(lang.Default())
	a := testdata(t, "go", "orig", "a.go")
	b := testdata(t, "go", "clone", "b.go")
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: a, Content: read(t, a)}}},
		{ID: "b", Files: []compare.FileInput{{Path: b, Content: read(t, b)}}},
	}, compare.EngineOptions{Language: "go", MinMatch: 6, Threshold: 0.2, TopK: 5})
	if len(res.Pairs) == 0 || res.Pairs[0].Similarity < 0.5 {
		t.Fatalf("go clone sim low: %+v errs=%v", res.Pairs, res.ParseErrors)
	}
}

func TestCCloneSkipsInclude(t *testing.T) {
	eng := compare.NewEngine(lang.Default())
	a := testdata(t, "c", "orig", "a.c")
	b := testdata(t, "c", "clone", "b.c")
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: a, Content: read(t, a)}}},
		{ID: "b", Files: []compare.FileInput{{Path: b, Content: read(t, b)}}},
	}, compare.EngineOptions{Language: "c", MinMatch: 8, Threshold: 0.2, TopK: 5})
	if len(res.Pairs) == 0 || res.Pairs[0].Similarity < 0.6 {
		t.Fatalf("c clone sim low: %+v", res)
	}
}
