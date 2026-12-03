package callback

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/auth"
)

const defaultMaxInFlight = 64

// Config 单个出站回调目标（URL 来自 yaml）。
type Config struct {
	Name           string
	URL            string
	Timeout        time.Duration
	MaxRetries     int
	RetryBackoff   time.Duration
	AllowPrivateIP bool
	AccessKeyID    string
	SignSecret     string
}

// Dispatcher 多目标出站：终态并行扇出。
type Dispatcher struct {
	targets []*target
	client  *http.Client
	sem     chan struct{}
}

type target struct {
	cfg Config
}

// NewDispatcher 由若干目标构建；空列表表示不回调。
func NewDispatcher(cfgs []Config, maxInFlight int) *Dispatcher {
	if maxInFlight <= 0 {
		maxInFlight = defaultMaxInFlight
	}
	d := &Dispatcher{
		client: &http.Client{
			Timeout: 0,
			Transport: &http.Transport{
				MaxIdleConns:        maxInFlight * 2,
				MaxIdleConnsPerHost: 16,
				IdleConnTimeout:     30 * time.Second,
			},
		},
		sem: make(chan struct{}, maxInFlight),
	}
	for _, cfg := range cfgs {
		cfg = normalize(cfg)
		if strings.TrimSpace(cfg.URL) == "" {
			continue
		}
		cp := cfg
		d.targets = append(d.targets, &target{cfg: cp})
	}
	return d
}

func normalize(cfg Config) Config {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 3 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.RetryBackoff <= 0 {
		cfg.RetryBackoff = 500 * time.Millisecond
	}
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		cfg.AccessKeyID = "similarity"
	}
	if strings.TrimSpace(cfg.Name) == "" {
		cfg.Name = cfg.URL
	}
	return cfg
}

// Enabled 是否至少有一个有效回调目标。
func (d *Dispatcher) Enabled() bool {
	return d != nil && len(d.targets) > 0
}

// Payload 与 GetJob 对齐的推送体（仅摘要 + 落盘路径，无 pairs 明细）。
type Payload struct {
	JobID           string  `json:"job_id"`
	Status          string  `json:"status"`
	Phase           string  `json:"phase,omitempty"`
	SubmissionTotal int     `json:"submission_total,omitempty"`
	SubmissionDone  int     `json:"submission_done,omitempty"`
	PairTotal       int     `json:"pair_total,omitempty"`
	PairDone        int     `json:"pair_done,omitempty"`
	Error           string  `json:"error,omitempty"`
	PairCount       int     `json:"pair_count,omitempty"`
	ParseErrorCount int     `json:"parse_error_count,omitempty"`
	MaxSimilarity   float64 `json:"max_similarity,omitempty"`
	OutputDir       string  `json:"output_dir,omitempty"`
	PairsFile       string  `json:"pairs_file,omitempty"`
	ManifestFile    string  `json:"manifest_file,omitempty"`
	ParseErrorsFile string  `json:"parse_errors_file,omitempty"`
}

// NotifyResult 单个目标投递结果。
type NotifyResult struct {
	Name string
	Host string
	Err  error
}

// NotifyAll 并行推送到全部目标；各目标独立重试。
func (d *Dispatcher) NotifyAll(ctx context.Context, payload Payload) []NotifyResult {
	if d == nil || len(d.targets) == 0 {
		return nil
	}
	body, err := json.Marshal(payload)
	if err != nil {
		out := make([]NotifyResult, len(d.targets))
		for i, t := range d.targets {
			out[i] = NotifyResult{Name: t.cfg.Name, Err: err}
		}
		return out
	}

	results := make([]NotifyResult, len(d.targets))
	var wg sync.WaitGroup
	for i, t := range d.targets {
		wg.Add(1)
		go func(idx int, tgt *target) {
			defer wg.Done()
			host := ""
			if u, e := url.Parse(tgt.cfg.URL); e == nil {
				host = u.Host
			}
			res := NotifyResult{Name: tgt.cfg.Name, Host: host}
			select {
			case <-ctx.Done():
				res.Err = ctx.Err()
				results[idx] = res
				return
			case d.sem <- struct{}{}:
			}
			defer func() { <-d.sem }()
			res.Err = d.notifyOne(ctx, tgt, body, payload.JobID)
			results[idx] = res
		}(i, t)
	}
	wg.Wait()
	return results
}

func (d *Dispatcher) notifyOne(ctx context.Context, tgt *target, body []byte, jobID string) error {
	cfg := tgt.cfg
	if strings.TrimSpace(cfg.SignSecret) == "" {
		return fmt.Errorf("Callbacks[%s].SignSecret 未配置", cfg.Name)
	}
	if err := ValidateURL(cfg.URL, cfg.AllowPrivateIP); err != nil {
		return err
	}
	var last error
	attempts := cfg.MaxRetries + 1
	for i := 0; i < attempts; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(cfg.RetryBackoff * time.Duration(i)):
			}
		}
		reqCtx := ctx
		var cancel context.CancelFunc
		if cfg.Timeout > 0 {
			reqCtx, cancel = context.WithTimeout(ctx, cfg.Timeout)
		}
		last = d.postOnce(reqCtx, cfg, body, jobID)
		if cancel != nil {
			cancel()
		}
		if last == nil {
			return nil
		}
	}
	return last
}

func (d *Dispatcher) postOnce(ctx context.Context, cfg Config, body []byte, jobID string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.URL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	ts := fmt.Sprintf("%d", time.Now().Unix())
	nonce := randomNonce(16)
	accessKey := cfg.AccessKeyID
	canonical := auth.BuildCanonical(accessKey, ts, nonce, auth.BodySHA256Hex(body))
	sign := auth.Sign(cfg.SignSecret, canonical)

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", jobID)
	req.Header.Set("X-Similarity-Job-Id", jobID)
	req.Header.Set("X-Access-Key", accessKey)
	req.Header.Set("X-Timestamp", ts)
	req.Header.Set("X-Nonce", nonce)
	req.Header.Set("X-Sign", sign)

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("callback status %d", resp.StatusCode)
	}
	return nil
}

func randomNonce(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ValidateURL 校验回调 URL；默认禁止私网。
func ValidateURL(raw string, allowPrivate bool) error {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("非法 Callbacks.URL")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("Callbacks.URL 仅支持 http/https")
	}
	if allowPrivate {
		return nil
	}
	host := u.Hostname()
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return fmt.Errorf("不允许私网 Callbacks.URL")
	}
	if ip := net.ParseIP(host); ip != nil {
		if isPrivateOrLocal(ip) {
			return fmt.Errorf("不允许私网 Callbacks.URL")
		}
		return nil
	}
	addrs, err := net.LookupIP(host)
	if err != nil || len(addrs) == 0 {
		return fmt.Errorf("Callbacks.URL 主机不可解析")
	}
	for _, ip := range addrs {
		if isPrivateOrLocal(ip) {
			return fmt.Errorf("不允许私网 Callbacks.URL")
		}
	}
	return nil
}

func isPrivateOrLocal(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}
