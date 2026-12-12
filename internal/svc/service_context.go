package svc

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"strings"
	"time"

	"github.com/jiangbyte/light-similarity/internal/config"
	"github.com/jiangbyte/light-similarity/internal/logic"
	"github.com/jiangbyte/light-similarity/internal/netutil"
	"github.com/jiangbyte/light-similarity/internal/queue"
	"github.com/jiangbyte/light-similarity/internal/registry"
	"github.com/jiangbyte/light-similarity/pb"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/ingest"
	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/jiangbyte/light-similarity/pkg/resultfile"
)

// ServiceContext 共享依赖：比对引擎、结果落盘、etcd 注册、NATS 队列。
type ServiceContext struct {
	Config   config.Config
	Engine   *compare.Engine
	Results  *resultfile.Registry
	Registry *registry.Registry
	Queue    *queue.Worker
}

// NewServiceContext 组装运行时依赖。
func NewServiceContext(c config.Config) *ServiceContext {
	eng := compare.NewEngine(lang.Default())
	ttl := time.Duration(c.Compare.TaskTTLSeconds) * time.Second

	outRoot := strings.TrimSpace(c.Compare.OutputRoot)
	if outRoot == "" {
		outRoot = "outputs"
	}
	if !filepath.IsAbs(outRoot) {
		if abs, err := filepath.Abs(outRoot); err == nil {
			outRoot = abs
		}
	}
	results := resultfile.NewRegistry(outRoot, ttl)

	svcCtx := &ServiceContext{
		Config:  c,
		Engine:  eng,
		Results: results,
	}

	// 注册地址：显式配置优先；通配 Host（0.0.0.0/::）自动替换为本机出口 IP。
	// 仅在需要推导时才探测，避免无谓依赖网络。
	detectedIP := ""
	if needDetectIP(c) {
		detectedIP = netutil.DetectIP()
	}
	svcCtx.Registry = registry.New(c.EtcdRegistry, registry.NodeInfo{
		NodeID:       c.EtcdRegistry.NodeID,
		HTTPAddr:     netutil.AdvertiseAddr(advertiseHTTP(c), detectedIP),
		GRPCAddr:     netutil.AdvertiseAddr(advertiseGRPC(c), detectedIP),
		Capabilities: eng.Reg.Languages(),
	}, func() (int64, int, bool) {
		var inFlight int64
		if svcCtx.Queue != nil {
			inFlight = svcCtx.Queue.InFlight()
		}
		return inFlight, natsConcurrency(c), true
	})

	natsCfg := c.Nats
	if natsCfg.Concurrency <= 0 {
		natsCfg.Concurrency = compare.DefaultMaxConcurrent
	}
	svcCtx.Queue = queue.New(natsCfg, queue.RunnerFunc(svcCtx.RunCompare))

	return svcCtx
}

// RunCompare 执行一次比对并落盘，返回 NATS 结果摘要。
func (s *ServiceContext) RunCompare(ctx context.Context, taskID string, in *pb.CompareRequest) (out *pb.CompareResult, err error) {
	defer func() {
		if r := recover(); r != nil {
			out = nil
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	if in == nil {
		return nil, fmt.Errorf("请求为空")
	}
	params := logic.FromPBCompareParams(in)
	inputs, err := s.resolveInputs(in)
	if err != nil {
		return nil, err
	}
	// 服务端配额：提交数 / 单提交文件数（source_dir 由 ingest 已限，这里兜底内联）
	if s.Config.Compare.MaxSubmissions > 0 && len(inputs) > s.Config.Compare.MaxSubmissions {
		return nil, fmt.Errorf("提交数超限: %d > %d", len(inputs), s.Config.Compare.MaxSubmissions)
	}
	for _, sub := range inputs {
		if s.Config.Compare.MaxFilesPerSubmission > 0 && len(sub.Files) > s.Config.Compare.MaxFilesPerSubmission {
			return nil, fmt.Errorf("提交 %s 文件数超限", sub.ID)
		}
	}
	opt := s.BuildEngineOpt(true, params)
	res := s.Engine.Run(ctx, inputs, opt)
	sum, err := s.Results.Persist(taskID, res, opt)
	if err != nil {
		return nil, err
	}
	return logic.ToPBCompareResult(sum), nil
}

// resolveInputs 解析输入来源：source_dir（相对 SubmissionRoot，NFS 共享）优先，否则内联 submissions。
func (s *ServiceContext) resolveInputs(in *pb.CompareRequest) ([]compare.SubmissionInput, error) {
	sourceDir := strings.TrimSpace(in.SourceDir)
	if sourceDir != "" {
		root := strings.TrimSpace(s.Config.Compare.SubmissionRoot)
		if root == "" {
			return nil, fmt.Errorf("未配置 Compare.SubmissionRoot，无法使用 source_dir")
		}
		abs, err := ingest.ResolveUnderRoot(root, sourceDir)
		if err != nil {
			return nil, fmt.Errorf("非法 source_dir: %w", err)
		}
		inputs, err := ingest.LoadDir(abs, s.IngestOpt(in.Language))
		if err != nil {
			return nil, err
		}
		return inputs, nil
	}
	return logic.InlineSubmissions(in)
}

// IngestOpt 从配置生成摄入限制。
func (s *ServiceContext) IngestOpt(language string) ingest.Options {
	return ingest.Options{
		Language:              language,
		MaxSourceBytes:        s.Config.Compare.MaxSourceBytes,
		MaxArchiveBytes:       s.Config.Compare.MaxArchiveBytes,
		MaxSubmissions:        s.Config.Compare.MaxSubmissions,
		MaxFilesPerSubmission: s.Config.Compare.MaxFilesPerSubmission,
	}
}

// BuildEngineOpt 以代码默认为底，再用请求参数覆盖；batch 时 OmitMatches 默认 true。
func (s *ServiceContext) BuildEngineOpt(batch bool, p logic.CompareParams) compare.EngineOptions {
	opt := compare.DefaultEngineOptions()
	opt.Language = p.Language
	if s.Config.Compare.MaxSourceBytes > 0 {
		opt.MaxSourceBytes = s.Config.Compare.MaxSourceBytes
	}
	if batch {
		opt.OmitMatches = compare.DefaultOmitMatchesBatch
	}
	if p.MinMatch > 0 {
		opt.MinMatch = p.MinMatch
	}
	if p.Threshold > 0 {
		opt.Threshold = p.Threshold
	}
	if p.TopK > 0 {
		opt.TopK = p.TopK
	}
	if p.Workers > 0 {
		opt.MaxConcurrent = p.Workers
	}
	if p.TokenizeWorkers > 0 {
		opt.TokenizeWorkers = p.TokenizeWorkers
	}
	if p.NGramSize > 0 {
		opt.NGramSize = p.NGramSize
	}
	if p.MaxCandidatePairs > 0 {
		opt.MaxCandidatePairs = p.MaxCandidatePairs
	}
	if p.MaxMatches > 0 {
		opt.MaxMatches = p.MaxMatches
	}
	if p.EnableLSH != nil {
		opt.EnableLSH = *p.EnableLSH
	}
	if p.OmitMatches != nil {
		opt.OmitMatches = *p.OmitMatches
	}
	return opt
}

func natsConcurrency(c config.Config) int {
	if c.Nats.Concurrency > 0 {
		return c.Nats.Concurrency
	}
	return compare.DefaultMaxConcurrent
}

// needDetectIP 判断是否需要自动探测本机 IP（存在未显式配置的通配地址）。
func needDetectIP(c config.Config) bool {
	if c.Http.Enabled && c.EtcdRegistry.AdvertiseHTTP == "" && wildcardHost(fmt.Sprintf("%s:%d", c.Host, c.Port)) {
		return true
	}
	if c.Grpc.Enabled && c.EtcdRegistry.AdvertiseGRPC == "" && wildcardHost(c.RpcServerConf.ListenOn) {
		return true
	}
	return false
}

func wildcardHost(addr string) bool {
	if addr == "" {
		return false
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	return host == "" || host == "0.0.0.0" || host == "::"
}

func advertiseHTTP(c config.Config) string {
	if c.EtcdRegistry.AdvertiseHTTP != "" {
		return c.EtcdRegistry.AdvertiseHTTP
	}
	if !c.Http.Enabled {
		return ""
	}
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

func advertiseGRPC(c config.Config) string {
	if c.EtcdRegistry.AdvertiseGRPC != "" {
		return c.EtcdRegistry.AdvertiseGRPC
	}
	if !c.Grpc.Enabled {
		return ""
	}
	return c.RpcServerConf.ListenOn
}
