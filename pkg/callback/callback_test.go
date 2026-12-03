package callback

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/auth"
)

func TestValidateURL(t *testing.T) {
	if err := ValidateURL("ftp://x.com/cb", false); err == nil {
		t.Fatal("want reject ftp")
	}
	if err := ValidateURL("http://127.0.0.1/cb", false); err == nil {
		t.Fatal("want reject loopback")
	}
	if err := ValidateURL("http://127.0.0.1/cb", true); err != nil {
		t.Fatal(err)
	}
}

func TestDispatcherNotifyAllSigned(t *testing.T) {
	var hits atomic.Int32
	secret := "cb-secret"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		res := auth.Verify(auth.VerifyInput{
			Cred: auth.Credentials{
				AccessKey: r.Header.Get("X-Access-Key"),
				Timestamp: r.Header.Get("X-Timestamp"),
				Nonce:     r.Header.Get("X-Nonce"),
				Sign:      r.Header.Get("X-Sign"),
			},
			Body:   body,
			Secret: secret,
			Skew:   5 * time.Minute,
		})
		if !res.OK {
			t.Errorf("bad sign: %s", res.Reason)
			w.WriteHeader(401)
			return
		}
		if r.Header.Get("X-Similarity-Job-Id") == "" || r.Header.Get("Idempotency-Key") == "" {
			t.Error("missing job headers")
		}
		hits.Add(1)
		w.WriteHeader(204)
	}))
	defer srv.Close()

	d := NewDispatcher([]Config{{
		URL: srv.URL, SignSecret: secret, AccessKeyID: "similarity",
		Timeout: time.Second, AllowPrivateIP: true,
	}}, 4)
	results := d.NotifyAll(context.Background(), Payload{JobID: "j1", Status: "done"})
	if len(results) != 1 || results[0].Err != nil {
		t.Fatalf("results=%+v", results)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits=%d", hits.Load())
	}
}

func TestCallbackRetryThenOK(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := hits.Add(1)
		if n == 1 {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()

	d := NewDispatcher([]Config{{
		URL: srv.URL, SignSecret: "s", AllowPrivateIP: true,
		MaxRetries: 2, RetryBackoff: 10 * time.Millisecond, Timeout: time.Second,
	}}, 2)
	results := d.NotifyAll(context.Background(), Payload{JobID: "t", Status: "failed"})
	if results[0].Err != nil {
		t.Fatal(results[0].Err)
	}
	if hits.Load() < 2 {
		t.Fatalf("hits=%d", hits.Load())
	}
}

func TestDualCallbackFanout(t *testing.T) {
	var a, b atomic.Int32
	sa := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		a.Add(1)
		w.WriteHeader(200)
	}))
	defer sa.Close()
	sb := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.Add(1)
		w.WriteHeader(200)
	}))
	defer sb.Close()

	d := NewDispatcher([]Config{
		{Name: "a", URL: sa.URL, SignSecret: "s1", AllowPrivateIP: true, Timeout: time.Second},
		{Name: "b", URL: sb.URL, SignSecret: "s2", AllowPrivateIP: true, Timeout: time.Second},
	}, 4)
	res := d.NotifyAll(context.Background(), Payload{JobID: "fan", Status: "done"})
	if len(res) != 2 || res[0].Err != nil || res[1].Err != nil {
		t.Fatalf("%+v", res)
	}
	if a.Load() != 1 || b.Load() != 1 {
		t.Fatalf("a=%d b=%d", a.Load(), b.Load())
	}
}
