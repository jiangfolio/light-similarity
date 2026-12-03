package jobstore

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/callback"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/jiangbyte/light-similarity/pkg/resultfile"
)

func TestJobCallbackOnDone(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.ReadAll(r.Body)
		hits.Add(1)
		w.WriteHeader(204)
	}))
	defer srv.Close()

	hooks := callback.NewDispatcher([]callback.Config{{
		URL: srv.URL, SignSecret: "s", AllowPrivateIP: true, Timeout: time.Second,
	}}, 2)
	eng := compare.NewEngine(lang.Default())
	results := resultfile.NewRegistry(t.TempDir(), time.Hour)
	store := New(eng, results, time.Hour, 8, hooks)

	a := []byte("package main\nfunc A() int { s:=0; for i:=1;i<=3;i++{s+=i}; return s }\n")
	b := []byte("package main\nfunc B() int { t:=0; for j:=1;j<=3;j++{t+=j}; return t }\n")
	j, err := store.Submit(context.Background(), []compare.SubmissionInput{
		{ID: "a", Files: []compare.FileInput{{Path: "a.go", Content: a}}},
		{ID: "b", Files: []compare.FileInput{{Path: "b.go", Content: b}}},
	}, compare.EngineOptions{
		Language: "go", MinMatch: 4, Threshold: 0.1, TopK: 5,
		MaxConcurrent: 2, OmitMatches: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	deadline := time.Now().Add(10 * time.Second)
	for {
		got, ok := store.Get(j.ID)
		if !ok {
			t.Fatal("missing")
		}
		if got.Status == StatusDone {
			break
		}
		if got.Status == StatusFailed {
			t.Fatalf("failed: %s", got.Error)
		}
		if time.Now().After(deadline) {
			t.Fatal("timeout")
		}
		time.Sleep(20 * time.Millisecond)
	}
	deadline = time.Now().Add(3 * time.Second)
	for hits.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if hits.Load() != 1 {
		t.Fatalf("callback hits=%d", hits.Load())
	}
}
