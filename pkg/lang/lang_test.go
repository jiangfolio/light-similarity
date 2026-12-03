package lang_test

import (
	"strings"
	"testing"

	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

func TestRegistryResolve(t *testing.T) {
	r := lang.Default()
	f, err := r.Resolve("", "Main.java")
	if err != nil || f.Language() != "java" {
		t.Fatalf("java ext: %v %v", f, err)
	}
	f, err = r.Get("python")
	if err != nil || f.Language() != "python" {
		t.Fatal(err)
	}
}

func TestJavaIgnoresIdentifierNames(t *testing.T) {
	r := lang.Default()
	f, _ := r.Get("java")
	a, err := f.Tokenize("a.java", []byte(`int foo = 1; if (foo > 0) { bar(foo); }`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.Tokenize("b.java", []byte(`int x = 1; if (x > 0) { baz(x); }`))
	if err != nil {
		t.Fatal(err)
	}
	if tokenize.StringSeq(a) != tokenize.StringSeq(b) {
		t.Fatalf("renamed should match\nA=%s\nB=%s", tokenize.StringSeq(a), tokenize.StringSeq(b))
	}
}

func TestCSkipsInclude(t *testing.T) {
	r := lang.Default()
	f, _ := r.Get("c")
	toks, err := f.Tokenize("a.c", []byte("#include <stdio.h>\nint main() { return 0; }\n"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range toks {
		if strings.Contains(strings.ToLower(tok.Value), "stdio") {
			t.Fatalf("include should be skipped: %+v", toks)
		}
	}
	if len(toks) < 3 {
		t.Fatalf("expected tokens from main, got %v", toks)
	}
}
