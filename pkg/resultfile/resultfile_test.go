package resultfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/compare"
)

func TestWriteRequiresFileAddresses(t *testing.T) {
	s := New(t.TempDir())
	_, err := s.Write("r1", compare.EngineResult{
		Pairs: []compare.PairResult{{A: "a", B: "b", Similarity: 1}},
	}, compare.EngineOptions{})
	if err == nil {
		t.Fatal("expected error without a_files")
	}

	sum, err := s.Write("r2", compare.EngineResult{
		Pairs: []compare.PairResult{{
			A: "a", B: "b", AFiles: []string{"a.go"}, BFiles: []string{"b.go"},
			Similarity: 0.9,
			Matches: []compare.Match{{
				AFile: "a.go", BFile: "b.go", AStart: 0, AEnd: 3, BStart: 0, BEnd: 3, Length: 3,
				AStartLine: 1, AEndLine: 3, BStartLine: 1, BEndLine: 3,
			}},
		}},
		Submissions: []compare.SubmissionMeta{
			{ID: "a", Files: []compare.FileMeta{{Path: "a.go", Bytes: 10, Content: "package a\n"}}},
			{ID: "b", Files: []compare.FileMeta{{Path: "b.go", Bytes: 10, Content: "package b\n"}}},
		},
	}, compare.EngineOptions{Language: "go", MinMatch: 4})
	if err != nil {
		t.Fatal(err)
	}
	if sum.PairCount != 1 || sum.PairsFile == "" {
		t.Fatalf("%+v", sum)
	}
	raw, err := os.ReadFile(filepath.Join(s.Root, sum.PairsFile))
	if err != nil {
		t.Fatal(err)
	}
	var line compare.PairResult
	if err := json.Unmarshal(raw, &line); err != nil {
		t.Fatal(err)
	}
	if line.AFiles[0] != "a.go" || line.Matches[0].AFile != "a.go" {
		t.Fatalf("%+v", line)
	}
	manRaw, err := os.ReadFile(filepath.Join(s.Root, sum.ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	var man Manifest
	if err := json.Unmarshal(manRaw, &man); err != nil {
		t.Fatal(err)
	}
	if len(man.Submissions) != 2 || man.Submissions[0].Files[0].Content == "" {
		t.Fatalf("manifest should embed source: %+v", man.Submissions)
	}
}
