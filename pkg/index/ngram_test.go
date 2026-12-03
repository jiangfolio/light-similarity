package index

import (
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

func mk(vals ...string) []tokenize.Token {
	out := make([]tokenize.Token, len(vals))
	for i, v := range vals {
		out[i] = tokenize.Token{Kind: tokenize.KindKeyword, Value: v}
	}
	return out
}

func TestPartialIndexFindsClones(t *testing.T) {
	shared := mk("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "SEMI", "END", "WHILE", "LT")
	docs := []Doc{
		{ID: "a", Tokens: append(mk("FUNC", "A"), shared...)},
		{ID: "b", Tokens: append(mk("FUNC", "B"), shared...)},
		{ID: "c", Tokens: mk("CLASS", "IDENT", "LBRACE", "FIELD", "IDENT", "SEMI", "RBRACE", "IMPORT", "IDENT", "PACKAGE")},
	}
	pi := NewPartialIndex(docs, 4, 0)
	cands := pi.Candidates(1)
	found := false
	for _, c := range cands {
		if (docs[c.I].ID == "a" && docs[c.J].ID == "b") || (docs[c.I].ID == "b" && docs[c.J].ID == "a") {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected a-b candidate, got %+v", cands)
	}
}

func TestLSHBucketsSimilar(t *testing.T) {
	fpsA := Fingerprints(mk("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "SEMI", "END", "WHILE"), 3)
	fpsB := Fingerprints(mk("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "SEMI", "END", "WHILE"), 3)
	fpsC := Fingerprints(mk("CLASS", "X", "Y", "Z", "FIELD", "A", "B", "C", "D", "E", "F", "G"), 3)
	lsh := NewMinHashLSH(32, 8)
	pairs := lsh.CandidatePairs([][]uint64{fpsA, fpsB, fpsC})
	ab := false
	for _, p := range pairs {
		if p.I == 0 && p.J == 1 {
			ab = true
		}
	}
	if !ab {
		t.Fatalf("LSH should pair identical fingerprints, got %+v", pairs)
	}
}
