package compare

import (
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

func toks(vals ...string) []tokenize.Token {
	out := make([]tokenize.Token, len(vals))
	for i, v := range vals {
		out[i] = tokenize.Token{Kind: tokenize.KindKeyword, Value: v, Start: i, End: i + 1}
	}
	return out
}

func TestGSTIdentical(t *testing.T) {
	a := toks("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "CALL", "IDENT", "SEMI", "END")
	b := append([]tokenize.Token{}, a...)
	r := GST(a, b, Options{MinMatch: 4})
	if r.Similarity < 0.99 {
		t.Fatalf("identical sim=%v want ~1, matches=%d", r.Similarity, len(r.Matches))
	}
}

func TestGSTRenamedStillHigh(t *testing.T) {
	// 结构相同：标识符已归一化为 IDENT，改名不应影响
	a := toks("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "CALL", "IDENT", "SEMI", "END", "WHILE", "IDENT", "LT", "NUM")
	b := toks("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "CALL", "IDENT", "SEMI", "END", "WHILE", "IDENT", "LT", "NUM")
	r := GST(a, b, Options{MinMatch: 5})
	if r.Similarity < 0.99 {
		t.Fatalf("renamed structure sim=%v", r.Similarity)
	}
}

func TestGSTUnrelatedLow(t *testing.T) {
	a := toks("IF", "IDENT", "EQ", "NUM", "THEN", "ASSIGN", "IDENT", "PLUS", "NUM", "SEMI", "END", "RETURN")
	b := toks("CLASS", "IDENT", "LBRACE", "FIELD", "IDENT", "SEMI", "METHOD", "IDENT", "LPAREN", "RPAREN", "RBRACE", "IMPORT")
	r := GST(a, b, Options{MinMatch: 4})
	if r.Similarity > 0.3 {
		t.Fatalf("unrelated sim=%v too high", r.Similarity)
	}
}

func TestGSTPartialOverlap(t *testing.T) {
	shared := []string{"WHILE", "IDENT", "LT", "NUM", "DO", "ASSIGN", "IDENT", "PLUS", "NUM", "SEMI", "ENDWHILE", "RETURN"}
	a := append(toks("FUNC", "IDENT", "LPAREN", "RPAREN"), toks(shared...)...)
	b := append(toks("CLASS", "IDENT", "LBRACE"), toks(shared...)...)
	r := GST(a, b, Options{MinMatch: 5})
	if r.Similarity < 0.5 {
		t.Fatalf("partial overlap sim=%v too low, matches=%v", r.Similarity, r.Matches)
	}
	if len(r.Matches) == 0 {
		t.Fatal("expected at least one match tile")
	}
}

func TestGSTMinMatchGate(t *testing.T) {
	a := toks("A", "B", "C")
	b := toks("A", "B", "C")
	r := GST(a, b, Options{MinMatch: 5})
	if r.Similarity != 0 || len(r.Matches) != 0 {
		t.Fatalf("below min match should be empty, got %+v", r)
	}
}
