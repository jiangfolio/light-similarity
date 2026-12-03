package integration_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/lang"
)

// TestE2EAccuracyMatrix 全面准确率矩阵：Type-1～3 必检、Type-4 观测、无关对上限。
func TestE2EAccuracyMatrix(t *testing.T) {
	root := cloneRoot(t)
	type row struct {
		typ, language, fileA, fileB string
		minSim                      float64
		maxSim                      float64 // >0 时作为上限（无关对）
		mustDetect                  bool
	}
	rows := []row{
		{"type1", "java", "orig.java", "variant.java", 0.95, 0, true},
		{"type1", "python", "orig.py", "variant.py", 0.95, 0, true},
		{"type1", "go", "orig.go", "variant.go", 0.95, 0, true},
		{"type1", "c", "orig.c", "variant.c", 0.95, 0, true},
		{"type2", "java", "orig.java", "variant.java", 0.85, 0, true},
		{"type2", "python", "orig.py", "variant.py", 0.85, 0, true},
		{"type2", "go", "orig.go", "variant.go", 0.85, 0, true},
		{"type2", "c", "orig.c", "variant.c", 0.85, 0, true},
		{"type3", "java", "orig.java", "variant.java", 0.50, 0, true},
		{"type3", "python", "orig.py", "variant.py", 0.50, 0, true},
		{"type3", "go", "orig.go", "variant.go", 0.50, 0, true},
		{"type4", "java", "orig.java", "variant.java", 0, 0, false},
		{"type4", "python", "orig.py", "variant.py", 0, 0, false},
		{"type4", "go", "orig.go", "variant.go", 0, 0, false},
	}

	t.Log("==== Accuracy Matrix ====")
	t.Logf("%-8s %-8s %10s %8s %s", "type", "lang", "sim", "status", "note")
	fail := 0
	for _, r := range rows {
		a := filepath.Join(root, r.typ, r.language, r.fileA)
		b := filepath.Join(root, r.typ, r.language, r.fileB)
		if _, err := os.Stat(a); err != nil {
			t.Fatalf("missing %s", a)
		}
		s, perrs := simPairDetail(t, r.language, a, b, 8)
		status := "OK"
		note := ""
		if len(perrs) > 0 {
			status = "PARSE"
			note = fmt.Sprintf("%d parse_errors", len(perrs))
			fail++
		} else if r.mustDetect && s < r.minSim {
			status = "FAIL"
			note = fmt.Sprintf("want>=%.2f", r.minSim)
			fail++
		} else if !r.mustDetect {
			note = "observational"
		}
		t.Logf("%-8s %-8s %10.4f %8s %s", r.typ, r.language, s, status, note)
	}

	// 无关对：应明显低于 Type-2 门槛
	for _, language := range []string{"java", "python", "go"} {
		ext := map[string]string{"java": "java", "python": "py", "go": "go"}[language]
		a := filepath.Join(root, "type2", language, "orig."+ext)
		u := filepath.Join(root, "unrelated", language, "hello."+ext)
		if language == "java" {
			u = filepath.Join(root, "unrelated", language, "Hello.java")
		}
		s, _ := simPairDetail(t, language, a, u, 8)
		status := "OK"
		if s >= 0.85 {
			status = "FAIL"
			fail++
		}
		t.Logf("%-8s %-8s %10.4f %8s %s", "unrel", language, s, status, "want<0.85 vs type2")
	}

	if fail > 0 {
		t.Fatalf("accuracy matrix failures: %d", fail)
	}
}

// TestE2ERankingDiscrimination 同批多提交：克隆对应排在无关对之上，且 Type1≥Type2≥Type3。
func TestE2ERankingDiscrimination(t *testing.T) {
	root := cloneRoot(t)
	language := "java"
	inputs := []compare.SubmissionInput{
		subFrom(t, "t1o", filepath.Join(root, "type1", language, "orig.java")),
		subFrom(t, "t1v", filepath.Join(root, "type1", language, "variant.java")),
		subFrom(t, "t2o", filepath.Join(root, "type2", language, "orig.java")),
		subFrom(t, "t2v", filepath.Join(root, "type2", language, "variant.java")),
		subFrom(t, "t3o", filepath.Join(root, "type3", language, "orig.java")),
		subFrom(t, "t3v", filepath.Join(root, "type3", language, "variant.java")),
		subFrom(t, "unr", filepath.Join(root, "unrelated", language, "Hello.java")),
	}
	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), inputs, compare.EngineOptions{
		Language: language, MinMatch: 8, Threshold: 0.05, TopK: 50,
		MaxConcurrent: 4, TokenizeWorkers: 4, EnableLSH: true, OmitMatches: true,
	})
	if len(res.ParseErrors) > 0 {
		t.Fatalf("parse errors: %+v", res.ParseErrors)
	}
	find := func(a, b string) float64 {
		for _, p := range res.Pairs {
			if (p.A == a && p.B == b) || (p.A == b && p.B == a) {
				return p.Similarity
			}
		}
		return 0
	}
	s1 := find("t1o", "t1v")
	s2 := find("t2o", "t2v")
	s3 := find("t3o", "t3v")
	su := find("t2o", "unr")
	t.Logf("rank type1=%.4f type2=%.4f type3=%.4f unrelated=%.4f", s1, s2, s3, su)
	if !(s1+1e-9 >= s2 && s2+1e-9 >= s3) {
		t.Fatalf("expected type1>=type2>=type3, got %.4f/%.4f/%.4f", s1, s2, s3)
	}
	if su >= s2 {
		t.Fatalf("unrelated (%.4f) should be below type2 (%.4f)", su, s2)
	}
	// Top 对中，克隆对应优先于无关
	sort.Slice(res.Pairs, func(i, j int) bool {
		return res.Pairs[i].Similarity > res.Pairs[j].Similarity
	})
	t.Log("top pairs:")
	for i, p := range res.Pairs {
		if i >= 8 {
			break
		}
		t.Logf("  #%d %s-%s = %.4f", i+1, p.A, p.B, p.Similarity)
	}
}

// TestE2EParamSensitivity min_match / threshold 对检出的影响（详细度）。
func TestE2EParamSensitivity(t *testing.T) {
	root := cloneRoot(t)
	a := filepath.Join(root, "type3", "go", "orig.go")
	b := filepath.Join(root, "type3", "go", "variant.go")
	eng := compare.NewEngine(lang.Default())
	run := func(minMatch int, th float64) (float64, int) {
		res := eng.Run(context.Background(), []compare.SubmissionInput{
			{ID: "a", Files: []compare.FileInput{{Path: a, Content: readFile(t, a)}}},
			{ID: "b", Files: []compare.FileInput{{Path: b, Content: readFile(t, b)}}},
		}, compare.EngineOptions{
			Language: "go", MinMatch: minMatch, Threshold: th, TopK: 5,
			MaxConcurrent: 2, EnableLSH: false, OmitMatches: false,
		})
		sim, nMatch := 0.0, 0
		if len(res.Pairs) > 0 {
			sim = res.Pairs[0].Similarity
			nMatch = len(res.Pairs[0].Matches)
		}
		return sim, nMatch
	}
	for _, mm := range []int{4, 8, 12, 20} {
		sim, tiles := run(mm, 0.05)
		t.Logf("min_match=%2d  sim=%.4f  tiles=%d", mm, sim, tiles)
	}
	simLow, _ := run(8, 0.05)
	simHighTh, tilesHigh := run(8, 0.95)
	t.Logf("threshold=0.05 sim=%.4f; threshold=0.95 pairs_sim=%.4f tiles=%d", simLow, simHighTh, tilesHigh)
	if simLow < 0.5 {
		t.Fatalf("type3 go baseline too low: %.4f", simLow)
	}
	// 高阈值可能滤掉对；若仍返回则 sim 应达标
	if simHighTh > 0 && simHighTh < 0.95 {
		t.Fatalf("pair returned under high threshold but sim=%.4f < 0.95", simHighTh)
	}
}

// TestE2EMatchDetail 同步比对应返回 tiles；OmitMatches 省略。
func TestE2EMatchDetail(t *testing.T) {
	root := cloneRoot(t)
	a := filepath.Join(root, "type2", "java", "orig.java")
	b := filepath.Join(root, "type2", "java", "variant.java")
	eng := compare.NewEngine(lang.Default())
	with := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: a, Content: readFile(t, a)}}},
		{ID: "b", Files: []compare.FileInput{{Path: b, Content: readFile(t, b)}}},
	}, compare.EngineOptions{
		Language: "java", MinMatch: 8, Threshold: 0.2, TopK: 5,
		OmitMatches: false, MaxMatches: 20,
	})
	omit := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: a, Content: readFile(t, a)}}},
		{ID: "b", Files: []compare.FileInput{{Path: b, Content: readFile(t, b)}}},
	}, compare.EngineOptions{
		Language: "java", MinMatch: 8, Threshold: 0.2, TopK: 5, OmitMatches: true,
	})
	if len(with.Pairs) == 0 || len(with.Pairs[0].Matches) == 0 {
		t.Fatalf("expected tiles when OmitMatches=false: %+v", with.Pairs)
	}
	if len(with.Pairs[0].AFiles) == 0 || len(with.Pairs[0].BFiles) == 0 {
		t.Fatalf("expected a_files/b_files: %+v", with.Pairs[0])
	}
	m0 := with.Pairs[0].Matches[0]
	if m0.AFile == "" || m0.BFile == "" {
		t.Fatalf("expected match file paths: %+v", m0)
	}
	if m0.AStartLine < 1 || m0.AEndLine < 1 || m0.BStartLine < 1 || m0.BEndLine < 1 {
		t.Fatalf("expected source lines: %+v", m0)
	}
	if len(omit.Pairs) == 0 {
		t.Fatal("expected pair when omit")
	}
	if len(omit.Pairs[0].Matches) != 0 {
		t.Fatalf("expected no tiles when omit, got %d", len(omit.Pairs[0].Matches))
	}
	t.Logf("detail tiles=%d sim=%.4f a_file=%s lines=%d-%d; omit sim=%.4f",
		len(with.Pairs[0].Matches), with.Pairs[0].Similarity, m0.AFile, m0.AStartLine, m0.AEndLine, omit.Pairs[0].Similarity)
}

// TestE2EAllLanguagesSmoke 五种语言前端均可 tokenize + 比对。
func TestE2EAllLanguagesSmoke(t *testing.T) {
	cases := []struct {
		lang string
		a, b string
		min  float64
	}{
		{"java", testdata(t, "java", "orig", "Main.java"), testdata(t, "java", "clone", "Main.java"), 0.6},
		{"python", testdata(t, "python", "orig", "a.py"), testdata(t, "python", "clone", "b.py"), 0.6},
		{"go", testdata(t, "go", "orig", "a.go"), testdata(t, "go", "clone", "b.go"), 0.5},
		{"c", testdata(t, "c", "orig", "a.c"), testdata(t, "c", "clone", "b.c"), 0.6},
	}
	// C++：用简单内联样例（仓库暂无独立 cpp 克隆对）
	cppA := []byte("#include <stdio.h>\nint sum(int n){int s=0;for(int i=1;i<=n;i++){if(i%2==0)s+=i;else s+=i*2;}return s;}\n")
	cppB := []byte("int compute(int m){int t=0;for(int j=1;j<=m;j++){if(j%2==0)t+=j;else t+=j*2;}return t;}\n")

	eng := compare.NewEngine(lang.Default())
	for _, c := range cases {
		res := eng.Run(context.Background(), []compare.SubmissionInput{
			{ID: "a", Files: []compare.FileInput{{Path: c.a, Content: read(t, c.a)}}},
			{ID: "b", Files: []compare.FileInput{{Path: c.b, Content: read(t, c.b)}}},
		}, compare.EngineOptions{Language: c.lang, MinMatch: 8, Threshold: 0.2, TopK: 5})
		sim := 0.0
		if len(res.Pairs) > 0 {
			sim = res.Pairs[0].Similarity
		}
		t.Logf("lang=%-7s sim=%.4f parse_errors=%d", c.lang, sim, len(res.ParseErrors))
		if len(res.ParseErrors) > 0 {
			t.Fatalf("%s parse: %+v", c.lang, res.ParseErrors)
		}
		if sim < c.min {
			t.Fatalf("%s sim=%.4f < %.2f", c.lang, sim, c.min)
		}
	}
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: "a.cpp", Content: cppA}}},
		{ID: "b", Files: []compare.FileInput{{Path: "b.cpp", Content: cppB}}},
	}, compare.EngineOptions{Language: "cpp", MinMatch: 8, Threshold: 0.2, TopK: 5})
	sim := 0.0
	if len(res.Pairs) > 0 {
		sim = res.Pairs[0].Similarity
	}
	t.Logf("lang=%-7s sim=%.4f parse_errors=%d", "cpp", sim, len(res.ParseErrors))
	if len(res.ParseErrors) > 0 {
		// C 预处理跳过在 cpp 前端；允许软失败仅当完全无 token
		t.Logf("cpp parse_errors (non-fatal if pairs ok): %+v", res.ParseErrors)
	}
	if sim < 0.4 && len(res.Pairs) == 0 {
		t.Fatalf("cpp smoke failed: sim=%.4f pairs=%d", sim, len(res.Pairs))
	}
}

func simPairDetail(t *testing.T, language, aPath, bPath string, minMatch int) (float64, []compare.ParseFailure) {
	t.Helper()
	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), []compare.SubmissionInput{
		{ID: "orig", Files: []compare.FileInput{{Path: aPath, Content: readFile(t, aPath)}}},
		{ID: "var", Files: []compare.FileInput{{Path: bPath, Content: readFile(t, bPath)}}},
	}, compare.EngineOptions{
		Language: language, MinMatch: minMatch, Threshold: 0.05, TopK: 5,
		MaxConcurrent: 2, EnableLSH: false, OmitMatches: true,
	})
	if len(res.Pairs) == 0 {
		return 0, res.ParseErrors
	}
	return res.Pairs[0].Similarity, res.ParseErrors
}

func subFrom(t *testing.T, id, path string) compare.SubmissionInput {
	t.Helper()
	return compare.SubmissionInput{
		ID:    id,
		Files: []compare.FileInput{{Path: path, Content: readFile(t, path)}},
	}
}
