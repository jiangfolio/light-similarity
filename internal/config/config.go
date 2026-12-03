package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/jiangbyte/light-similarity/pkg/auth"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config 单应用配置：HTTP + gRPC + 比对引擎。
type Config struct {
	rest.RestConf
	RpcServerConf zrpc.RpcServerConf `json:",optional"`
	Http          Toggle             `json:",optional"`
	Grpc          Toggle             `json:",optional"`
	Compare       CompareConf
	Auth          AuthConf
}

// Toggle 协议开关。
type Toggle struct {
	Enabled bool `json:",default=true"`
}

// CompareConf 相似度检测参数。
type CompareConf struct {
	MinMatch       int     `json:",default=12"`
	Threshold      float64 `json:",default=0.3"`
	TopK           int     `json:",default=100"`
	MaxConcurrent  int     `json:",default=8"`
	EnableLSH      bool    `json:",default=true"`
	NGramSize      int     `json:",default=5"`
	MaxSourceBytes int     `json:",default=1048576"`
	TaskTTLSeconds int     `json:",default=86400"`
}

// AccessKeyConf 一对公开 Id + 服务端 Secret。
type AccessKeyConf struct {
	Id     string `json:",optional"`
	Secret string `json:",optional"`
}

// AuthConf 类微信签名鉴权（可开关）。
type AuthConf struct {
	Enabled     bool            `json:",default=false"`
	SkewSeconds int             `json:",default=300"`
	AccessKeys  []AccessKeyConf `json:",optional"`
	NonceMax    int             `json:",default=100000"`
}

// Validate 校验关键配置。
func (c *Config) Validate() error {
	if c.Compare.MinMatch < 1 {
		return fmt.Errorf("Compare.MinMatch must be >= 1")
	}
	if c.Compare.MaxConcurrent < 1 {
		return fmt.Errorf("Compare.MaxConcurrent must be >= 1")
	}
	if c.Auth.Enabled && len(c.Auth.AccessKeys) == 0 {
		if os.Getenv("SIMILARITY_ACCESS_KEYS") == "" {
			return fmt.Errorf("Auth.Enabled 时需配置 AccessKeys 或 SIMILARITY_ACCESS_KEYS")
		}
	}
	return nil
}

// AuthKeyMap 合并 yaml 与环境变量密钥。
func (c *Config) AuthKeyMap() map[string]string {
	m := make(map[string]string)
	for _, k := range c.Auth.AccessKeys {
		id := strings.TrimSpace(k.Id)
		sec := strings.TrimSpace(k.Secret)
		if id != "" && sec != "" {
			m[id] = sec
		}
	}
	for id, sec := range auth.ParseAccessKeysEnv(os.Getenv("SIMILARITY_ACCESS_KEYS")) {
		m[id] = sec
	}
	return m
}
