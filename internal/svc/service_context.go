package svc

import (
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
	"github.com/zeromicro/go-zero/rest"
)

// ServiceContext 依赖注入容器。
type ServiceContext struct {
	Config         config.Config
	Engine         *compare.Engine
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

	return &ServiceContext{
		Config:         c,
		Engine:         eng,
		Jobs:           jobstore.New(eng, ttl, c.Compare.MaxInFlightJobs, hooks),
		Callbacks:      hooks,
		Verifier:       verifier,
		AuthMiddleware: authMw.Handle,
	}
}

// BuildEngineOpt 合并 yaml 默认与逐任务覆盖；batch=true 时 OmitMatches 默认走配置。
func (s *ServiceContext) BuildEngineOpt(batch bool, p types.CompareParams) compare.EngineOptions {
	opt := compare.EngineOptions{
		Language:          p.Language,
		MinMatch:          s.Config.Compare.MinMatch,
		Threshold:         s.Config.Compare.Threshold,
		TopK:              s.Config.Compare.TopK,
		MaxConcurrent:     s.Config.Compare.MaxConcurrent,
		TokenizeWorkers:   s.Config.Compare.TokenizeWorkers,
		NGramSize:         s.Config.Compare.NGramSize,
		EnableLSH:         s.Config.Compare.EnableLSH,
		MaxSourceBytes:    s.Config.Compare.MaxSourceBytes,
		MaxCandidatePairs: s.Config.Compare.MaxCandidatePairs,
	}
	if batch {
		opt.OmitMatches = s.Config.Compare.OmitMatches
	} else {
		opt.OmitMatches = false
	}

	// 1. 数值类：>0 覆盖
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
	// 2. 布尔类：指针非 nil 才覆盖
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
