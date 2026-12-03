package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Credentials 待验签的公开参数。
type Credentials struct {
	AccessKey string
	Timestamp string
	Nonce     string
	Sign      string
}

// BuildCanonical 构造待签字符串（字段名字典序）。
func BuildCanonical(accessKey, timestamp, nonce, bodySHA256Hex string) string {
	return fmt.Sprintf(
		"access_key=%s&body_sha256=%s&nonce=%s&timestamp=%s",
		accessKey, bodySHA256Hex, nonce, timestamp,
	)
}

// BodySHA256Hex 对 body 做 sha256 十六进制小写。
func BodySHA256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// Sign 使用 secret 对 canonical 做 HMAC-SHA256。
func Sign(secret, canonical string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyResult 验签结果。
type VerifyResult struct {
	OK     bool
	Reason string
}

// VerifyInput 一次完整验签输入。
type VerifyInput struct {
	Cred         Credentials
	Body         []byte
	Secret       string
	Now          time.Time
	Skew         time.Duration
	RejectBearer bool
}

// CheckSkew 校验 timestamp 是否在允许窗口内。
func CheckSkew(timestamp string, now time.Time, skew time.Duration) VerifyResult {
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return VerifyResult{Reason: "skew"}
	}
	if skew <= 0 {
		skew = 5 * time.Minute
	}
	if now.IsZero() {
		now = time.Now()
	}
	delta := now.Unix() - ts
	if delta < 0 {
		delta = -delta
	}
	if delta > int64(skew.Seconds()) {
		return VerifyResult{Reason: "skew"}
	}
	return VerifyResult{OK: true}
}

// Verify 校验时间窗与签名。
func Verify(in VerifyInput) VerifyResult {
	if in.RejectBearer {
		return VerifyResult{Reason: "bearer_forbidden"}
	}
	c := in.Cred
	if c.AccessKey == "" || c.Timestamp == "" || c.Nonce == "" || c.Sign == "" {
		return VerifyResult{Reason: "missing"}
	}
	if len(c.Nonce) < 8 {
		return VerifyResult{Reason: "missing"}
	}
	if res := CheckSkew(c.Timestamp, in.Now, in.Skew); !res.OK {
		return res
	}
	if in.Secret == "" {
		return VerifyResult{Reason: "unknown_key"}
	}
	canonical := BuildCanonical(c.AccessKey, c.Timestamp, c.Nonce, BodySHA256Hex(in.Body))
	expect := Sign(in.Secret, canonical)
	got := strings.ToLower(strings.TrimSpace(c.Sign))
	if len(got) != len(expect) || subtle.ConstantTimeCompare([]byte(got), []byte(expect)) != 1 {
		return VerifyResult{Reason: "bad_sign"}
	}
	return VerifyResult{OK: true}
}
