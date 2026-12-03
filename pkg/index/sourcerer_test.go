package index

import (
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

func TestPrefixLenFormula(t *testing.T) {
	// |b|=10, θ=0.8 → need=8 → prefix=10-8+1=3
	if PrefixLen(10, 0.8) != 3 {
		t.Fatalf("got %d", PrefixLen(10, 0.8))
	}
}

func TestSizeFilter(t *testing.T) {
	if CanMeetThreshold(3, 10, 0.8) {
		t.Fatal("3 vs 10 should fail θ=0.8")
	}
	if !CanMeetThreshold(9, 10, 0.8) {
		t.Fatal("9 vs 10 should pass θ=0.8")
	}
}

func TestSCCFindsSimilarBags(t *testing.T) {
	shared := mk("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "SEMI", "END", "WHILE", "LT", "RETURN")
	docs := []Doc{
		{ID: "a", Tokens: append(mk("FUNC", "A"), shared...)},
		{ID: "b", Tokens: append(mk("FUNC", "B"), shared...)},
		{ID: "c", Tokens: mk("CLASS", "IDENT", "LBRACE", "FIELD", "IDENT", "SEMI", "RBRACE", "IMPORT", "IDENT", "PACKAGE", "STATIC", "VOID")},
	}
	pi := NewPartialIndexSCC(docs, 0.5)
	cands := pi.Candidates()
	found := false
	for _, c := range cands {
		if (docs[c.I].ID == "a" && docs[c.J].ID == "b") || (docs[c.I].ID == "b" && docs[c.J].ID == "a") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a-b, got %+v", cands)
	}
}

func TestOverlapUpperBound(t *testing.T) {
	if OverlapUpperBound(2, 3, 1) != 3 {
		t.Fatal(OverlapUpperBound(2, 3, 1))
	}
	_ = tokenize.KindKeyword
}
