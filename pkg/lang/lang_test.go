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
	a, err := f.Tokenize("a.java", []byte(`class A { int foo(int n){ int s=0; if(n>0){s=s+n;} return s; } }`))
	if err != nil {
		t.Fatal(err)
	}
	b, err := f.Tokenize("b.java", []byte(`class B { int bar(int m){ int t=0; if(m>0){t=t+m;} return t; } }`))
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
	toks, err := f.Tokenize("a.c", []byte("#include <stdio.h>\nint main(void) { return 0; }\n"))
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

func TestGoANTLR(t *testing.T) {
	r := lang.Default()
	f, _ := r.Get("go")
	toks, err := f.Tokenize("a.go", []byte("package main\nfunc F(n int) int { if n > 0 { return n } return 0 }\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) < 5 {
		t.Fatalf("too few tokens: %v", toks)
	}
}
