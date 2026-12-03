package compare

import (
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

func tok(line, col int) tokenize.Token {
	return tokenize.Token{Line: line, Column: col}
}

func TestRemapMatchWithinFiles(t *testing.T) {
	aSpans := []FileSpan{
		{Path: "a1.java", Start: 0, End: 10},
		{Path: "a2.java", Start: 10, End: 20},
	}
	bSpans := []FileSpan{
		{Path: "b1.java", Start: 0, End: 15},
	}
	aTokens := make([]tokenize.Token, 20)
	bTokens := make([]tokenize.Token, 15)
	for i := range aTokens {
		aTokens[i] = tok(100+i, 1)
	}
	for i := range bTokens {
		bTokens[i] = tok(200+i, 2)
	}
	m, ok := RemapMatch(Match{AStart: 12, AEnd: 18, BStart: 2, BEnd: 8, Length: 6}, aTokens, bTokens, aSpans, bSpans)
	if !ok {
		t.Fatal("expected remap ok")
	}
	if m.AFile != "a2.java" || m.BFile != "b1.java" {
		t.Fatalf("files: %+v", m)
	}
	if m.AStart != 2 || m.AEnd != 8 || m.BStart != 2 || m.BEnd != 8 {
		t.Fatalf("local idx: %+v", m)
	}
	if m.AStartLine != 112 || m.AEndLine != 117 || m.BStartLine != 202 || m.BEndLine != 207 {
		t.Fatalf("lines: %+v", m)
	}
	if m.AStartCol != 1 || m.BStartCol != 2 {
		t.Fatalf("cols: %+v", m)
	}
}

func TestRemapMatchCrossFileDropped(t *testing.T) {
	aSpans := []FileSpan{{Path: "a.java", Start: 0, End: 10}}
	bSpans := []FileSpan{{Path: "b.java", Start: 0, End: 10}}
	aTokens := make([]tokenize.Token, 12)
	bTokens := make([]tokenize.Token, 10)
	for i := range aTokens {
		aTokens[i] = tok(i+1, 0)
	}
	for i := range bTokens {
		bTokens[i] = tok(i+1, 0)
	}
	_, ok := RemapMatch(Match{AStart: 8, AEnd: 12, BStart: 0, BEnd: 4, Length: 4}, aTokens, bTokens, aSpans, bSpans)
	if ok {
		t.Fatal("cross-file tile should drop")
	}
}

func TestRemapMatchMissingLineDropped(t *testing.T) {
	aSpans := []FileSpan{{Path: "a.java", Start: 0, End: 5}}
	bSpans := []FileSpan{{Path: "b.java", Start: 0, End: 5}}
	aTokens := []tokenize.Token{tok(1, 0), tok(0, 0), tok(3, 0), tok(4, 0), tok(5, 0)}
	bTokens := []tokenize.Token{tok(1, 0), tok(2, 0), tok(3, 0), tok(4, 0), tok(5, 0)}
	_, ok := RemapMatch(Match{AStart: 1, AEnd: 3, BStart: 0, BEnd: 2, Length: 2}, aTokens, bTokens, aSpans, bSpans)
	if ok {
		t.Fatal("tile with Line<=0 should drop")
	}
}
