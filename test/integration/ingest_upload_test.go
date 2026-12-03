package integration_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jiangbyte/light-similarity/common/response"
	"github.com/jiangbyte/light-similarity/internal/config"
	jobhandler "github.com/jiangbyte/light-similarity/internal/handler/job"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/ingest"
	"github.com/jiangbyte/light-similarity/pkg/lang"
)

func TestIngestDirThenEngine(t *testing.T) {
	root := t.TempDir()
	mustWriteFile(t, filepath.Join(root, "alice", "a.go"), read(t, testdata(t, "go", "orig", "a.go")))
	mustWriteFile(t, filepath.Join(root, "bob", "b.go"), read(t, testdata(t, "go", "clone", "b.go")))

	subs, err := ingest.LoadDir(root, ingest.Options{Language: "go"})
	if err != nil {
		t.Fatal(err)
	}
	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), subs, compare.EngineOptions{
		Language: "go", MinMatch: 6, Threshold: 0.2, TopK: 5,
		MaxConcurrent: 4, TokenizeWorkers: 4, OmitMatches: true,
	})
	if len(res.Pairs) == 0 {
		t.Fatal("expected at least one pair")
	}
}

func TestParallelTokenizeSmoke(t *testing.T) {
	a := read(t, testdata(t, "go", "orig", "a.go"))
	b := read(t, testdata(t, "go", "clone", "b.go"))
	inputs := make([]compare.SubmissionInput, 0, 8)
	for i := 0; i < 4; i++ {
		inputs = append(inputs,
			compare.SubmissionInput{ID: "a" + string(rune('0'+i)), Files: []compare.FileInput{{Path: "a.go", Content: a}}},
			compare.SubmissionInput{ID: "b" + string(rune('0'+i)), Files: []compare.FileInput{{Path: "b.go", Content: b}}},
		)
	}
	eng := compare.NewEngine(lang.Default())
	res := eng.Run(context.Background(), inputs, compare.EngineOptions{
		Language: "go", MinMatch: 6, Threshold: 0.15, TopK: 20,
		MaxConcurrent: 4, TokenizeWorkers: 4, OmitMatches: true, EnableLSH: true,
	})
	if len(res.Pairs) == 0 {
		t.Fatal("expected pairs from parallel tokenize smoke")
	}
}

func TestUploadJobMultipart(t *testing.T) {
	response.Setup()
	c := config.Config{}
	c.Name = "test"
	c.Host = "127.0.0.1"
	c.Port = 0
	c.MaxBytes = 8 << 20
	c.Compare.MinMatch = 6
	c.Compare.Threshold = 0.2
	c.Compare.TopK = 10
	c.Compare.MaxConcurrent = 4
	c.Compare.EnableLSH = true
	c.Compare.OmitMatches = true
	c.Compare.MaxArchiveBytes = 8 << 20
	c.Compare.MaxInFlightJobs = 8
	c.Compare.TaskTTLSeconds = 3600
	c.Auth.Enabled = false

	ctx := svc.NewServiceContext(c)
	h := jobhandler.UploadJobHandler(ctx)

	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	w1, _ := zw.Create("alice/a.go")
	_, _ = w1.Write(read(t, testdata(t, "go", "orig", "a.go")))
	w2, _ := zw.Create("bob/b.go")
	_, _ = w2.Write(read(t, testdata(t, "go", "clone", "b.go")))
	_ = zw.Close()

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile("file", "subs.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(fw, bytes.NewReader(zipBuf.Bytes())); err != nil {
		t.Fatal(err)
	}
	_ = mw.WriteField("language", "go")
	_ = mw.WriteField("min_match", "6")
	_ = mw.WriteField("threshold", "0.2")
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs/upload", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rr.Code, rr.Body.String())
	}

	var env struct {
		Code int `json:"code"`
		Data struct {
			Id     string `json:"id"`
			Status string `json:"status"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rr.Body.Bytes(), &env); err != nil {
		t.Fatal(err)
	}
	if env.Code != 0 || env.Data.Id == "" {
		t.Fatalf("unexpected resp: %s", rr.Body.String())
	}

	deadline := time.Now().Add(15 * time.Second)
	for {
		j, ok := ctx.Jobs.Get(env.Data.Id)
		if !ok {
			t.Fatal("job missing")
		}
		if j.Status == "done" {
			if len(j.Result.Pairs) == 0 {
				t.Fatal("expected pairs after upload job")
			}
			if j.Phase != "done" {
				t.Fatalf("phase=%s", j.Phase)
			}
			return
		}
		if j.Status == "failed" {
			t.Fatalf("job failed: %s", j.Error)
		}
		if time.Now().After(deadline) {
			t.Fatal("timeout waiting for job")
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func mustWriteFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}
