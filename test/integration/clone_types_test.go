package integration_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/lang"
)

type cloneCase struct {
	typ, lang, orig, variant string
	minSim                   float64
	mustDetect               bool
}

func cloneRoot(t *testing.T) string {
	t.Helper()
	p := filepath.Join("..", "testdata", "clones")
	if _, err := os.Stat(p); err != nil {
		t.Fatal(err)
	}
	return p
}

func readFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func simPair(t *testing.T, language, aPath, bPath string, minMatch int) float64 {
	t.Helper()
	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "orig", Files: []compare.FileInput{{Path: aPath, Content: readFile(t, aPath)}}},
		{ID: "var", Files: []compare.FileInput{{Path: bPath, Content: readFile(t, bPath)}}},
	}, compare.EngineOptions{
		Language: language, MinMatch: minMatch, Threshold: 0.05, TopK: 5, MaxConcurrent: 2, EnableLSH: false,
	})
	if len(res.ParseErrors) > 0 {
		t.Fatalf("parse errors: %+v", res.ParseErrors)
	}
	if len(res.Pairs) == 0 {
		return 0
	}
	return res.Pairs[0].Similarity
}

func TestCloneTypesMatrix(t *testing.T) {
	root := cloneRoot(t)
	cases := []cloneCase{
		{"type1", "java", "orig.java", "variant.java", 0.95, true},
		{"type1", "python", "orig.py", "variant.py", 0.95, true},
		{"type1", "go", "orig.go", "variant.go", 0.95, true},
		{"type1", "c", "orig.c", "variant.c", 0.95, true},
		{"type2", "java", "orig.java", "variant.java", 0.85, true},
		{"type2", "python", "orig.py", "variant.py", 0.85, true},
		{"type2", "go", "orig.go", "variant.go", 0.85, true},
		{"type2", "c", "orig.c", "variant.c", 0.85, true},
		{"type3", "java", "orig.java", "variant.java", 0.50, true},
		{"type3", "python", "orig.py", "variant.py", 0.50, true},
		{"type3", "go", "orig.go", "variant.go", 0.50, true},
	}
	for _, c := range cases {
		c := c
		t.Run(c.typ+"/"+c.lang, func(t *testing.T) {
			a := filepath.Join(root, c.typ, c.lang, c.orig)
			b := filepath.Join(root, c.typ, c.lang, c.variant)
			s := simPair(t, c.lang, a, b, 8)
			t.Logf("similarity=%.4f", s)
			if c.mustDetect && s < c.minSim {
				t.Fatalf("sim=%.4f want >= %.2f", s, c.minSim)
			}
		})
	}
}

func TestCloneType4Observational(t *testing.T) {
	root := cloneRoot(t)
	for _, lang := range []string{"java", "python", "go"} {
		ext := map[string]string{"java": "java", "python": "py", "go": "go"}[lang]
		a := filepath.Join(root, "type4", lang, "orig."+ext)
		b := filepath.Join(root, "type4", lang, "variant."+ext)
		s := simPair(t, lang, a, b, 8)
		t.Logf("type4/%s similarity=%.4f (observational, no min floor)", lang, s)
	}
}

func TestUnrelatedBelowType2(t *testing.T) {
	root := cloneRoot(t)
	eng := compare.NewEngine(lang.Default())
	orig := filepath.Join(root, "type2", "java", "orig.java")
	unrel := filepath.Join(root, "unrelated", "java", "Hello.java")
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "orig", Files: []compare.FileInput{{Path: orig, Content: readFile(t, orig)}}},
		{ID: "unrel", Files: []compare.FileInput{{Path: unrel, Content: readFile(t, unrel)}}},
	}, compare.EngineOptions{Language: "java", MinMatch: 8, Threshold: 0.05, TopK: 5})
	sim := 0.0
	if len(res.Pairs) > 0 {
		sim = res.Pairs[0].Similarity
	}
	if sim >= 0.85 {
		t.Fatalf("unrelated sim=%.4f too high", sim)
	}
}
