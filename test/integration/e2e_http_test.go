package integration_test

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/jiangbyte/light-similarity/common/response"
	"github.com/jiangbyte/light-similarity/internal/config"
	"github.com/jiangbyte/light-similarity/internal/handler"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/ingest"
	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/zeromicro/go-zero/rest"
)

type envelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

// TestE2EHTTPFullPipeline health → compare → jobs → poll → upload → callback。
func TestE2EHTTPFullPipeline(t *testing.T) {
	response.Setup()

	var cbHits int
	cbBody := ""
	cbLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	cbSrv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		cbBody = string(b)
		cbHits++
		w.WriteHeader(204)
	})}
	go func() { _ = cbSrv.Serve(cbLn) }()
	defer cbSrv.Close()
	cbURL := "http://" + cbLn.Addr().String() + "/cb"

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	_ = ln.Close()

	c := config.Config{}
	c.Name = "e2e"
	c.Host = "127.0.0.1"
	c.Port = port
	c.Timeout = 60000
	c.MaxBytes = 16 << 20
	c.Http.Enabled = true
	c.Compare.MinMatch = 8
	c.Compare.Threshold = 0.2
	c.Compare.TopK = 20
	c.Compare.MaxConcurrent = 4
	c.Compare.EnableLSH = true
	c.Compare.OmitMatches = true
	c.Compare.MaxArchiveBytes = 8 << 20
	c.Compare.MaxInFlightJobs = 16
	c.Compare.TaskTTLSeconds = 3600
	c.Auth.Enabled = false
	c.Callbacks = []config.CallbackConf{{
		Name: "e2e", URL: cbURL, SignSecret: "e2e-secret",
		TimeoutMs: 2000, MaxRetries: 1, RetryBackoffMs: 50, AllowPrivateIP: true,
		AccessKeyId: "similarity",
	}}

	ctx := svc.NewServiceContext(c)
	if ctx.Callbacks == nil || !ctx.Callbacks.Enabled() {
		t.Fatal("callbacks not enabled")
	}

	server := rest.MustNewServer(c.RestConf, response.RestOptions()...)
	handler.RegisterHandlers(server, ctx)
	go server.Start()
	defer server.Stop()

	base := fmt.Sprintf("http://127.0.0.1:%d", port)
	waitHTTP(t, base+"/api/v1/health")

	// 1. health
	var health struct {
		Status     string   `json:"status"`
		Languages  []string `json:"languages"`
	}
	mustGET(t, base+"/api/v1/health", &health)
	if len(health.Languages) < 4 {
		t.Fatalf("health status=%q languages=%v", health.Status, health.Languages)
	}
	t.Logf("health status=%q languages=%v", health.Status, health.Languages)

	// 2. sync compare with params
	orig := string(read(t, testdata(t, "java", "orig", "Main.java")))
	clone := string(read(t, testdata(t, "java", "clone", "Main.java")))
	cmpBody := map[string]any{
		"language": "java", "min_match": 8, "threshold": 0.2, "top_k": 10,
		"omit_matches": false, "workers": 2,
		"submissions": []map[string]any{
			{"id": "orig", "files": []map[string]string{{"path": "Main.java", "content": orig}}},
			{"id": "clone", "files": []map[string]string{{"path": "Main.java", "content": clone}}},
		},
	}
	var cmp struct {
		Pairs []struct {
			A, B       string
			Similarity float64
			Matches    []any `json:"matches"`
		} `json:"pairs"`
	}
	mustPOSTJSON(t, base+"/api/v1/compare", cmpBody, &cmp)
	if len(cmp.Pairs) == 0 || cmp.Pairs[0].Similarity < 0.6 {
		t.Fatalf("compare pairs=%+v", cmp.Pairs)
	}
	if len(cmp.Pairs[0].Matches) == 0 {
		t.Fatal("expected match tiles when omit_matches=false")
	}
	t.Logf("compare sim=%.4f tiles=%d", cmp.Pairs[0].Similarity, len(cmp.Pairs[0].Matches))

	// 3. async job
	jobBody := map[string]any{
		"language": "java", "min_match": 8, "threshold": 0.2, "workers": 4,
		"omit_matches": true,
		"submissions": []map[string]any{
			{"id": "orig", "files": []map[string]string{{"path": "Main.java", "content": orig}}},
			{"id": "clone", "files": []map[string]string{{"path": "Main.java", "content": clone}}},
		},
	}
	var submitted struct {
		Id     string `json:"id"`
		Status string `json:"status"`
	}
	mustPOSTJSON(t, base+"/api/v1/jobs", jobBody, &submitted)
	if submitted.Id == "" {
		t.Fatal("empty job id")
	}
	job := waitJob(t, base, submitted.Id)
	if job.Status != "done" {
		t.Fatalf("job status=%s err=%s", job.Status, job.Error)
	}
	if len(job.Pairs) == 0 || job.Pairs[0].Similarity < 0.6 {
		t.Fatalf("job pairs=%+v", job.Pairs)
	}
	t.Logf("job phase=%s sim=%.4f submission_done=%d", job.Phase, job.Pairs[0].Similarity, job.SubmissionDone)

	// 4. upload zip
	var zipBuf bytes.Buffer
	zw := zip.NewWriter(&zipBuf)
	w1, _ := zw.Create("alice/a.go")
	_, _ = w1.Write(read(t, testdata(t, "go", "orig", "a.go")))
	w2, _ := zw.Create("bob/b.go")
	_, _ = w2.Write(read(t, testdata(t, "go", "clone", "b.go")))
	_ = zw.Close()

	var up struct {
		Id     string `json:"id"`
		Status string `json:"status"`
	}
	mustUpload(t, base+"/api/v1/jobs/upload", zipBuf.Bytes(), map[string]string{
		"language": "go", "min_match": "6", "threshold": "0.2", "workers": "4",
	}, &up)
	upJob := waitJob(t, base, up.Id)
	if upJob.Status != "done" || len(upJob.Pairs) == 0 {
		t.Fatalf("upload job=%+v", upJob)
	}
	t.Logf("upload sim=%.4f", upJob.Pairs[0].Similarity)

	// 5. callback received for async jobs
	deadline := time.Now().Add(5 * time.Second)
	for cbHits < 2 && time.Now().Before(deadline) {
		time.Sleep(30 * time.Millisecond)
	}
	if cbHits < 2 {
		t.Fatalf("callback hits=%d body=%s", cbHits, cbBody)
	}
	t.Logf("callbacks hits=%d sample_len=%d", cbHits, len(cbBody))
}

// TestE2EIngestDirAccuracy 目录摄入后引擎准确率。
func TestE2EIngestDirAccuracy(t *testing.T) {
	root := t.TempDir()
	src := cloneRoot(t)
	mustCopy(t, filepath.Join(src, "type2", "java", "orig.java"), filepath.Join(root, "alice", "Main.java"))
	mustCopy(t, filepath.Join(src, "type2", "java", "variant.java"), filepath.Join(root, "bob", "Main.java"))
	mustCopy(t, filepath.Join(src, "unrelated", "java", "Hello.java"), filepath.Join(root, "carol", "Hello.java"))

	inputs, err := ingest.LoadDir(root, ingest.Options{Language: "java"})
	if err != nil {
		t.Fatal(err)
	}
	engRes := compare.NewEngine(lang.Default()).Run(context.Background(), inputs, compare.EngineOptions{
		Language: "java", MinMatch: 8, Threshold: 0.05, TopK: 20,
		MaxConcurrent: 4, EnableLSH: true, OmitMatches: true,
	})
	var ab, ac float64
	for _, p := range engRes.Pairs {
		if (p.A == "alice" && p.B == "bob") || (p.A == "bob" && p.B == "alice") {
			ab = p.Similarity
		}
		if (p.A == "alice" && p.B == "carol") || (p.A == "carol" && p.B == "alice") {
			ac = p.Similarity
		}
	}
	t.Logf("dir batch alice-bob=%.4f alice-carol=%.4f pairs=%d", ab, ac, len(engRes.Pairs))
	if ab < 0.85 {
		t.Fatalf("type2 dir pair too low: %.4f", ab)
	}
	if ac >= ab {
		t.Fatalf("unrelated should rank below clone: %.4f >= %.4f", ac, ab)
	}
}

type jobView struct {
	Id              string  `json:"id"`
	Status          string  `json:"status"`
	Phase           string  `json:"phase"`
	Error           string  `json:"error"`
	SubmissionDone  int     `json:"submission_done"`
	Pairs           []struct {
		A, B       string
		Similarity float64
	} `json:"pairs"`
}

func waitHTTP(t *testing.T, url string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get(url)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode < 500 {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("server not ready: %v", err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func waitJob(t *testing.T, base, id string) jobView {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		var j jobView
		mustGET(t, base+"/api/v1/jobs/"+id, &j)
		if j.Status == "done" || j.Status == "failed" {
			return j
		}
		if time.Now().After(deadline) {
			t.Fatalf("job timeout: %+v", j)
		}
		time.Sleep(30 * time.Millisecond)
	}
}

func mustGET(t *testing.T, url string, out any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	decodeEnv(t, resp, out)
}

func mustPOSTJSON(t *testing.T, url string, body any, out any) {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	decodeEnv(t, resp, out)
}

func mustUpload(t *testing.T, url string, zipData []byte, fields map[string]string, out any) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "subs.zip")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(zipData)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	_ = mw.Close()
	resp, err := http.Post(url, mw.FormDataContentType(), &buf)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	decodeEnv(t, resp, out)
}

func decodeEnv(t *testing.T, resp *http.Response, out any) {
	t.Helper()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		t.Fatalf("envelope: %v body=%s", err, raw)
	}
	if env.Code != 0 {
		t.Fatalf("api code=%d msg=%s body=%s", env.Code, env.Message, raw)
	}
	if out == nil || len(env.Data) == 0 || string(env.Data) == "null" {
		return
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		t.Fatalf("data: %v raw=%s", err, env.Data)
	}
}

func mustCopy(t *testing.T, src, dst string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, b, 0o644); err != nil {
		t.Fatal(err)
	}
}
