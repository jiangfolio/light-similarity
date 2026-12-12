package e2e_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jiangbyte/light-similarity/pb"
	"github.com/nats-io/nats-server/v2/server"
	"github.com/nats-io/nats.go"
	clientv3 "go.etcd.io/etcd/client/v3"
	"go.etcd.io/etcd/server/v3/embed"
	"google.golang.org/protobuf/proto"
)

const (
	submitSubject = "similarity.tasks.submit"
	resultSubject = "similarity.tasks.result"
	submitStream  = "SIMILARITY_TASKS_SUBMIT"
	etcdPrefix    = "/light-similarity/nodes"
)

var (
	natsURL        string
	etcdClientURL  string
	outputRoot     string
	submissionRoot string
	serverCmd      *exec.Cmd
)

func testdata(t *testing.T, elems ...string) string {
	t.Helper()
	root := filepath.Join("..", "testdata")
	p := filepath.Join(append([]string{root}, elems...)...)
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("missing testdata %s: %v", p, err)
	}
	return p
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func freePort() int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		panic(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

func mustTempDir(prefix string) string {
	d, err := os.MkdirTemp("", "light-similarity-e2e-"+prefix)
	if err != nil {
		panic(err)
	}
	return d
}

func startNATS() string {
	port := freePort()
	opts := &server.Options{JetStream: true, Host: "127.0.0.1", Port: port, StoreDir: mustTempDir("nats")}
	srv, err := server.NewServer(opts)
	if err != nil {
		panic(err)
	}
	go srv.Start()
	if !srv.ReadyForConnections(10 * time.Second) {
		panic("nats server not ready")
	}
	return fmt.Sprintf("nats://127.0.0.1:%d", port)
}

func startEtcd() string {
	clientURL := fmt.Sprintf("http://127.0.0.1:%d", freePort())
	peerURL := fmt.Sprintf("http://127.0.0.1:%d", freePort())

	cfg := embed.NewConfig()
	cfg.Dir = mustTempDir("etcd")
	cfg.LogLevel = "error"
	cfg.ListenClientUrls = mustURLs(clientURL)
	cfg.AdvertiseClientUrls = mustURLs(clientURL)
	cfg.ListenPeerUrls = mustURLs(peerURL)
	cfg.AdvertisePeerUrls = mustURLs(peerURL)
	cfg.InitialCluster = "default=" + peerURL

	e, err := embed.StartEtcd(cfg)
	if err != nil {
		panic(err)
	}
	select {
	case <-e.Server.ReadyNotify():
	case <-time.After(10 * time.Second):
		e.Close()
		panic("etcd not ready")
	}
	return clientURL
}

func mustURLs(s string) []url.URL {
	u, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	return []url.URL{*u}
}

func TestMain(m *testing.M) {
	natsURL = startNATS()
	etcdClientURL = startEtcd()

	// 编译服务端二进制（可用 LIGHT_SIMILARITY_BIN 覆盖）。
	bin := os.Getenv("LIGHT_SIMILARITY_BIN")
	if bin == "" {
		binDir := mustTempDir("bin")
		bin = filepath.Join(binDir, "light-similarity")
		repoRoot, _ := filepath.Abs(filepath.Join("..", ".."))
		cmd := exec.Command("go", "build", "-o", bin, ".")
		cmd.Dir = repoRoot
		if out, err := cmd.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "build light-similarity: %v\n%s\n", err, out)
			os.Exit(1)
		}
	}

	httpPort := freePort()
	grpcPort := freePort()
	outputRoot = mustTempDir("out")
	submissionRoot = mustTempDir("submissions")
	httpURL := fmt.Sprintf("http://127.0.0.1:%d", httpPort)

	cfgPath := writeConfig(httpPort, grpcPort)

	serverCmd = exec.Command(bin, "-f", cfgPath)
	serverCmd.Stdout = os.Stderr
	serverCmd.Stderr = os.Stderr
	if err := serverCmd.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "start server: %v\n", err)
		os.Exit(1)
	}

	// 等 HTTP health 就绪。
	if !waitHealth(httpURL, 15*time.Second) {
		fmt.Fprintln(os.Stderr, "server health not ready")
		os.Exit(1)
	}
	// 等 worker 建好 submit 流。
	if !waitStream(natsURL, submitStream, 15*time.Second) {
		fmt.Fprintln(os.Stderr, "submit stream not created")
		os.Exit(1)
	}

	code := m.Run()

	// 收尾：杀掉并回收子进程（os.Exit 不执行 defer，需显式处理）。
	if serverCmd.Process != nil {
		_ = serverCmd.Process.Kill()
		_, _ = serverCmd.Process.Wait()
	}
	os.Exit(code)
}

func writeConfig(httpPort, grpcPort int) string {
	cfg := fmt.Sprintf(`Name: light-similarity
Host: 127.0.0.1
Port: %d
Timeout: 60000
MaxBytes: 67108864
Http:
  Enabled: true
Grpc:
  Enabled: true
RpcServerConf:
  Name: light-similarity.rpc
  ListenOn: 127.0.0.1:%d
Compare:
  SubmissionRoot: %q
  OutputRoot: %q
  TaskTTLSeconds: 604800
EtcdRegistry:
  Endpoints: [%q]
  Prefix: %s
  LeaseTTLSeconds: 15
Nats:
  Url: %q
  SubmitStream: %s
  ResultStream: SIMILARITY_TASKS_RESULT
  SubmitSubject: %s
  ResultSubject: %s
  Durable: light-similarity-workers
Log:
  Mode: console
  Level: error
`, httpPort, grpcPort, submissionRoot, outputRoot, etcdClientURL, etcdPrefix, natsURL, submitStream, submitSubject, resultSubject)

	path := filepath.Join(mustTempDir("cfg"), "similarity.yaml")
	if err := os.WriteFile(path, []byte(cfg), 0o644); err != nil {
		panic(err)
	}
	return path
}

func waitHealth(base string, d time.Duration) bool {
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		resp, err := http.Get(base + "/api/v1/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return true
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func waitStream(natsURL, stream string, d time.Duration) bool {
	nc, err := nats.Connect(natsURL)
	if err != nil {
		return false
	}
	defer nc.Close()
	js, err := nc.JetStream()
	if err != nil {
		return false
	}
	deadline := time.Now().Add(d)
	for time.Now().Before(deadline) {
		if _, err := js.StreamInfo(stream); err == nil {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

// connectResultSub 先订阅结果再发布任务，避免结果早于订阅到达被丢失。
func connectResultSub(t *testing.T) (*nats.Conn, *nats.Subscription, nats.JetStreamContext) {
	t.Helper()
	nc, err := nats.Connect(natsURL)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := nc.SubscribeSync(resultSubject)
	if err != nil {
		t.Fatal(err)
	}
	js, err := nc.JetStream()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { nc.Close() })
	return nc, sub, js
}

func publish(t *testing.T, js nats.JetStreamContext, sub *pb.TaskSubmit) {
	t.Helper()
	data, err := proto.Marshal(sub)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := js.Publish(submitSubject, data, nats.MsgId(sub.TaskId)); err != nil {
		t.Fatal(err)
	}
}

func receive(t *testing.T, sub *nats.Subscription, d time.Duration) *pb.TaskResult {
	t.Helper()
	msg, err := sub.NextMsg(d)
	if err != nil {
		t.Fatal(err)
	}
	var tr pb.TaskResult
	if err := proto.Unmarshal(msg.Data, &tr); err != nil {
		t.Fatal(err)
	}
	return &tr
}

func TestTaskCompare(t *testing.T) {
	orig := read(t, testdata(t, "python", "orig", "a.py"))
	clone := read(t, testdata(t, "python", "clone", "b.py"))

	// 源码预放到 SubmissionRoot（NFS 挂载点），消息只传相对 source_dir。
	dir := filepath.Join(submissionRoot, "e2e-compare")
	writeFile(t, filepath.Join(dir, "alice", "a.py"), orig)
	writeFile(t, filepath.Join(dir, "bob", "b.py"), clone)

	submit := &pb.TaskSubmit{
		TaskId: "e2e-task-1",
		Request: &pb.CompareRequest{
			Language:  "python",
			SourceDir: "e2e-compare",
			MinMatch:  8, Threshold: 0.2, TopK: 5,
		},
	}

	_, sub, js := connectResultSub(t)
	publish(t, js, submit)
	tr := receive(t, sub, 20*time.Second)

	if tr.TaskId != "e2e-task-1" {
		t.Fatalf("task id=%s", tr.TaskId)
	}
	if tr.State != "done" {
		t.Fatalf("state=%s error=%s", tr.State, tr.Error)
	}
	if tr.Result == nil || tr.Result.PairCount < 1 {
		t.Fatalf("result=%+v", tr.Result)
	}
	if tr.Result.MaxSimilarity < 0.5 {
		t.Fatalf("max similarity=%v too low", tr.Result.MaxSimilarity)
	}
	// 结果落盘
	manifest := filepath.Join(outputRoot, tr.Result.OutputDir, "manifest.json")
	if _, err := os.Stat(manifest); err != nil {
		t.Fatalf("manifest not found: %v", err)
	}
	pairs := filepath.Join(outputRoot, tr.Result.OutputDir, "pairs.jsonl")
	if _, err := os.Stat(pairs); err != nil {
		t.Fatalf("pairs not found: %v", err)
	}
}

func TestTaskFailed(t *testing.T) {
	// 只放一份提交，触发 ingest 的「至少两份」失败。
	dir := filepath.Join(submissionRoot, "e2e-fail")
	writeFile(t, filepath.Join(dir, "only-one", "a.py"), []byte("x = 1\n"))

	submit := &pb.TaskSubmit{
		TaskId: "e2e-task-fail",
		Request: &pb.CompareRequest{
			Language:  "python",
			SourceDir: "e2e-fail",
		},
	}

	_, sub, js := connectResultSub(t)
	publish(t, js, submit)
	tr := receive(t, sub, 20*time.Second)

	if tr.TaskId != "e2e-task-fail" {
		t.Fatalf("task id=%s", tr.TaskId)
	}
	if tr.State != "failed" || tr.Error == "" {
		t.Fatalf("state=%s error=%q", tr.State, tr.Error)
	}
}

func TestTaskBadMessage(t *testing.T) {
	orig := read(t, testdata(t, "go", "orig", "a.go"))
	clone := read(t, testdata(t, "go", "clone", "b.go"))

	_, sub, js := connectResultSub(t)

	// 坏消息（非 protobuf）应被 Term 丢弃，worker 继续处理后续任务。
	if _, err := js.Publish(submitSubject, []byte("not-a-protobuf")); err != nil {
		t.Fatal(err)
	}

	// 源码预放到 SubmissionRoot，消息只传相对 source_dir。
	dir := filepath.Join(submissionRoot, "e2e-bad-msg")
	writeFile(t, filepath.Join(dir, "a", "a.go"), orig)
	writeFile(t, filepath.Join(dir, "b", "b.go"), clone)

	submit := &pb.TaskSubmit{
		TaskId: "e2e-task-after-bad",
		Request: &pb.CompareRequest{
			Language:  "go",
			SourceDir: "e2e-bad-msg",
			MinMatch:  6, Threshold: 0.2, TopK: 5,
		},
	}
	publish(t, js, submit)
	tr := receive(t, sub, 20*time.Second)

	if tr.State != "done" {
		t.Fatalf("state=%s error=%s", tr.State, tr.Error)
	}
}

func TestEtcdRegistration(t *testing.T) {
	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{etcdClientURL},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer cli.Close()

	var node struct {
		NodeID       string   `json:"node_id"`
		Capabilities []string `json:"capabilities"`
		Healthy      bool     `json:"healthy"`
	}
	found := false
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		resp, err := cli.Get(ctx, etcdPrefix, clientv3.WithPrefix())
		cancel()
		if err == nil && resp.Count > 0 {
			for _, kv := range resp.Kvs {
				if strings.Contains(string(kv.Key), "/light-similarity/nodes/") {
					if err := json.Unmarshal(kv.Value, &node); err != nil {
						t.Fatal(err)
					}
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !found {
		t.Fatal("node not registered in etcd")
	}
	if node.NodeID == "" || !node.Healthy || len(node.Capabilities) == 0 {
		t.Fatalf("node info unexpected: %+v", node)
	}
}

func writeFile(t *testing.T, path string, content []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestTaskSourceDir 覆盖 source_dir 输入：源码预放到 SubmissionRoot（NFS 挂载点），消息只传相对目录。
func TestTaskSourceDir(t *testing.T) {
	orig := read(t, testdata(t, "go", "orig", "a.go"))
	clone := read(t, testdata(t, "go", "clone", "b.go"))

	dir := filepath.Join(submissionRoot, "smoke")
	writeFile(t, filepath.Join(dir, "alice", "main.go"), orig)
	writeFile(t, filepath.Join(dir, "bob", "main.go"), clone)

	submit := &pb.TaskSubmit{
		TaskId: "e2e-source-dir",
		Request: &pb.CompareRequest{
			Language:  "go",
			SourceDir: "smoke",
			MinMatch:  6, Threshold: 0.2, TopK: 5,
		},
	}

	_, sub, js := connectResultSub(t)
	publish(t, js, submit)
	tr := receive(t, sub, 20*time.Second)

	if tr.TaskId != "e2e-source-dir" {
		t.Fatalf("task id=%s", tr.TaskId)
	}
	if tr.State != "done" {
		t.Fatalf("state=%s error=%s", tr.State, tr.Error)
	}
	if tr.Result == nil || tr.Result.PairCount < 1 {
		t.Fatalf("result=%+v", tr.Result)
	}
	if tr.Result.MaxSimilarity < 0.5 {
		t.Fatalf("max similarity=%v too low", tr.Result.MaxSimilarity)
	}
}
