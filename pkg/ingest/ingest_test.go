package ingest

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDirSubdirs(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "alice", "a.go"), "package a\nfunc A(){}\n")
	mustWrite(t, filepath.Join(root, "bob", "b.go"), "package b\nfunc B(){}\n")
	mustWrite(t, filepath.Join(root, ".hidden", "x.go"), "package x\n")
	mustWrite(t, filepath.Join(root, "alice", ".DS_Store"), "junk")

	subs, err := LoadDir(root, Options{Language: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 {
		t.Fatalf("got %d submissions, want 2", len(subs))
	}
	ids := map[string]bool{}
	for _, s := range subs {
		ids[s.ID] = true
	}
	if !ids["alice"] || !ids["bob"] {
		t.Fatalf("unexpected ids: %+v", ids)
	}
}

func TestLoadDirFlat(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "a.go"), "package a\nfunc A(){}\n")
	mustWrite(t, filepath.Join(root, "b.go"), "package b\nfunc B(){}\n")
	mustWrite(t, filepath.Join(root, "readme.md"), "# hi")

	subs, err := LoadDir(root, Options{Language: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 {
		t.Fatalf("got %d, want 2", len(subs))
	}
}

func TestLoadArchiveZipTopDir(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	addZip(t, zw, "s1/main.go", "package s1\nfunc F(){}\n")
	addZip(t, zw, "s2/main.go", "package s2\nfunc G(){}\n")
	addZip(t, zw, "__MACOSX/._junk", "x")
	addZip(t, zw, "s1/.DS_Store", "x")
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	subs, err := LoadArchiveBytes(data, FormatZip, Options{Language: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 {
		t.Fatalf("got %d, want 2", len(subs))
	}
}

func TestLoadArchiveTarGzFlat(t *testing.T) {
	data := buildTarGz(t, map[string]string{
		"a.go": "package a\nfunc A(){}\n",
		"b.go": "package b\nfunc B(){}\n",
	})
	subs, err := LoadArchiveBytes(data, FormatTarGz, Options{Language: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if len(subs) != 2 {
		t.Fatalf("got %d, want 2", len(subs))
	}
}

func TestZipSlipRejected(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	addZip(t, zw, "../evil.go", "package evil\n")
	addZip(t, zw, "ok/a.go", "package a\nfunc A(){}\n")
	addZip(t, zw, "ok/b.go", "package b\nfunc B(){}\n")
	_ = zw.Close()
	// Zip Slip 条目被忽略；仍有 ok/ 两文件 → 一份提交不够
	_, err := LoadArchiveBytes(buf.Bytes(), FormatZip, Options{Language: "go"})
	if err == nil {
		t.Fatal("expected error (need >=2 submissions after slip reject)")
	}
}

func TestCleanEntryPathRejects(t *testing.T) {
	cases := []string{"../x.go", "/abs.go", "a/../../b.go"}
	for _, c := range cases {
		if _, err := cleanEntryPath(c); err == nil {
			t.Fatalf("expected reject for %q", c)
		}
	}
	ok, err := cleanEntryPath("alice/main.go")
	if err != nil || ok != "alice/main.go" {
		t.Fatalf("got %q %v", ok, err)
	}
}

func TestResolveUnderRoot(t *testing.T) {
	root := t.TempDir()
	p, err := ResolveUnderRoot(root, "contest/a")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(filepath.Dir(p)) != "contest" {
		t.Fatalf("unexpected path %s", p)
	}
	if _, err := ResolveUnderRoot(root, "../escape"); err == nil {
		t.Fatal("expected escape reject")
	}
	if _, err := ResolveUnderRoot(root, "/abs"); err == nil {
		t.Fatal("expected abs reject")
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func addZip(t *testing.T, zw *zip.Writer, name, content string) {
	t.Helper()
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
}

func buildTarGz(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for name, content := range files {
		hdr := &tar.Header{Name: name, Mode: 0o644, Size: int64(len(content))}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
