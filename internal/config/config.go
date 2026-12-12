package config

import (
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

// Config 单应用配置：HTTP + gRPC（仅 health）+ 比对引擎 + etcd 注册 + NATS 队列。
// etcd 与 NATS 为必须接入项；鉴权账号密码可选（不填则无鉴权直连）。
type Config struct {
	rest.RestConf
	RpcServerConf zrpc.RpcServerConf `json:",optional"`
	Http          Toggle             `json:",optional"`
	Grpc          Toggle             `json:",optional"`
	Compare       CompareConf
	EtcdRegistry  EtcdConf // 命名避免与 RpcServerConf 内嵌的 Etcd 冲突
	Nats          NatsConf
}

// Toggle 协议开关。
type Toggle struct {
	Enabled bool `json:",default=true"`
}

// CompareConf 服务端配额与作业限制（引擎参数默认值在 pkg/compare，由请求覆盖）。
type CompareConf struct {
	MaxSourceBytes        int    `json:",default=1048576"`
	MaxArchiveBytes       int    `json:",default=67108864"` // 归档输入仅 CLI 使用
	MaxSubmissions        int    `json:",default=5000"`
	MaxFilesPerSubmission int    `json:",default=64"`
	SubmissionRoot        string `json:",optional"`       // 源码输入根（NFS 挂载点，必填）
	OutputRoot            string `json:",optional"`       // 结果落盘根；空则 outputs；共享部署指向 NFS
	TaskTTLSeconds        int    `json:",default=604800"` // 7d
}

// EtcdConf 服务发现注册。
type EtcdConf struct {
	Endpoints       []string `json:",optional"`
	DialTimeoutMs   int      `json:",default=5000"`
	Prefix          string   `json:",default=/light-similarity/nodes"`
	NodeID          string   `json:",optional"` // 空则 hostname+随机后缀
	AdvertiseHTTP   string   `json:",optional"` // 空则 Host:Port；通配地址自动替换为本机出口 IP
	AdvertiseGRPC   string   `json:",optional"` // 空则 ListenOn；通配地址自动替换为本机出口 IP
	LeaseTTLSeconds int      `json:",default=15"`
	Username        string   `json:",optional"` // 可选；开启 etcd 鉴权时配置
	Password        string   `json:",optional"`
}

// NatsConf NATS JetStream 任务队列。
type NatsConf struct {
	Url             string `json:",optional"`
	SubmitStream    string `json:",optional"`
	ResultStream    string `json:",optional"`
	SubmitSubject   string `json:",optional"`
	ResultSubject   string `json:",optional"`
	Durable         string `json:",optional"`  // 同名 durable + 队列组实现多节点共享消费
	Concurrency     int    `json:",default=0"` // 0 => compare.DefaultMaxConcurrent
	AckWaitSeconds  int    `json:",default=30"`
	MaxDeliver      int    `json:",default=5"`
	CredentialsFile string `json:",optional"` // NATS 侧 nkey/creds（可选）
	Username        string `json:",optional"` // 可选；开启 NATS 鉴权时配置
	Password        string `json:",optional"`
}

// Validate 启动校验。
func (c *Config) Validate() error {
	if c.MaxBytes < 0 {
		return fmt.Errorf("MaxBytes 非法")
	}
	if c.Compare.TaskTTLSeconds < 0 {
		return fmt.Errorf("Compare.TaskTTLSeconds 非法")
	}
	if strings.TrimSpace(c.Compare.SubmissionRoot) == "" {
		return fmt.Errorf("Compare.SubmissionRoot 不能为空（源码输入根，NFS 共享）")
	}
	if len(c.EtcdRegistry.Endpoints) == 0 {
		return fmt.Errorf("EtcdRegistry.Endpoints 不能为空")
	}
	if c.EtcdRegistry.LeaseTTLSeconds < 0 {
		return fmt.Errorf("EtcdRegistry.LeaseTTLSeconds 非法")
	}
	if strings.TrimSpace(c.Nats.Url) == "" {
		return fmt.Errorf("Nats.Url 不能为空")
	}
	if strings.TrimSpace(c.Nats.SubmitSubject) == "" ||
		strings.TrimSpace(c.Nats.ResultSubject) == "" ||
		strings.TrimSpace(c.Nats.Durable) == "" {
		return fmt.Errorf("Nats 的 SubmitSubject/ResultSubject/Durable 不能为空")
	}
	if c.Nats.Concurrency < 0 || c.Nats.AckWaitSeconds < 0 || c.Nats.MaxDeliver < 0 {
		return fmt.Errorf("Nats 并发/重试参数非法")
	}
	return nil
}
