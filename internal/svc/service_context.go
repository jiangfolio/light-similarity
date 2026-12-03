package svc

import (
	"path/filepath"
	"strings"
	"time"

	"github.com/jiangbyte/light-similarity/internal/config"
	"github.com/jiangbyte/light-similarity/internal/middleware"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/auth"
	"github.com/jiangbyte/light-similarity/pkg/callback"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/ingest"
	"github.com/jiangbyte/light-similarity/pkg/jobstore"
	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/jiangbyte/light-similarity/pkg/resultfile"
	"github.com/zeromicro/go-zero/rest"
)

// ServiceContext 依赖注入容器。
type ServiceContext struct {
	Config         config.Config
	Engine         *compare.Engine
	Results        *resultfile.Registry
	Jobs           *jobstore.Store
	Callbacks      *callback.Dispatcher
	Verifier       *auth.Verifier
	AuthMiddleware rest.Middleware
}

// NewServiceContext 组装运行时依赖。
func NewServiceContext(c config.Config) *ServiceContext {
	reg := lang.Default()
	eng := compare.NewEngine(reg)
	ttl := time.Duration(c.Compare.TaskTTLSeconds) * time.Second
	skew := time.Duration(c.Auth.SkewSeconds) * time.Second
	keys := auth.NewAtomicKeys(c.AuthKeyMap())
	verifier := &auth.Verifier{
		Keys:   keys,
		Nonces: auth.NewNonceStore(skew, c.Auth.NonceMax),
		Skew:   skew,
	}
	authMw := middleware.NewAuthMiddleware(c.Auth.Enabled, c.MaxBytes, verifier)

	cbCfgs := make([]callback.Config, 0, len(c.Callbacks))
	for _, cb := range c.Callbacks {
		cbCfgs = append(cbCfgs, callback.Config{
			Name:           cb.Name,
			URL:            cb.URL,
			Timeout:        time.Duration(cb.TimeoutMs) * time.Millisecond,
			MaxRetries:     cb.MaxRetries,
			RetryBackoff:   time.Duration(cb.RetryBackoffMs) * time.Millisecond,
			AllowPrivateIP: cb.AllowPrivateIP,
			AccessKeyID:    cb.AccessKeyId,
			SignSecret:     cb.SignSecret,
		})
	}
	hooks := callback.NewDispatcher(cbCfgs, 0)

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

	return &ServiceContext{
		Config:         c,
		Engine:         eng,
		Results:        results,
		Jobs:           jobstore.New(eng, results, ttl, c.Compare.MaxInFlightJobs, hooks),
		Callbacks:      hooks,
		Verifier:       verifier,
		AuthMiddleware: authMw.Handle,
	}
}

// BuildEngineOpt 以代码默认为底，再用请求参数覆盖；batch 时 OmitMatches 默认 true。
func (s *ServiceContext) BuildEngineOpt(batch bool, p types.CompareParams) compare.EngineOptions {
	// 1. 代码默认 + 服务端单文件字节上限
	opt := compare.DefaultEngineOptions()
	opt.Language = p.Language
	if s.Config.Compare.MaxSourceBytes > 0 {
		opt.MaxSourceBytes = s.Config.Compare.MaxSourceBytes
	}
	// 2. 同步保留匹配块；批量默认省略
	if batch {
		opt.OmitMatches = compare.DefaultOmitMatchesBatch
	}

	// 3. 数值类：>0 覆盖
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
	// 4. 布尔类：指针非 nil 才覆盖
	if p.EnableLSH != nil {
		opt.EnableLSH = *p.EnableLSH
	}
	if p.OmitMatches != nil {
		opt.OmitMatches = *p.OmitMatches
	}
	return opt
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
