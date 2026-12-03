package svc

import (
	"time"

	"github.com/jiangbyte/light-similarity/internal/config"
	"github.com/jiangbyte/light-similarity/internal/middleware"
	"github.com/jiangbyte/light-similarity/pkg/auth"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/jobstore"
	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/zeromicro/go-zero/rest"
)

// ServiceContext 依赖注入容器。
type ServiceContext struct {
	Config         config.Config
	Engine         *compare.Engine
	Jobs           *jobstore.Store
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
	return &ServiceContext{
		Config:         c,
		Engine:         eng,
		Jobs:           jobstore.New(eng, ttl),
		Verifier:       verifier,
		AuthMiddleware: authMw.Handle,
	}
}

// EngineOpt 从配置与请求覆盖生成引擎参数。
func (s *ServiceContext) EngineOpt(language string, minMatch int, threshold float64, topK int) compare.EngineOptions {
	opt := compare.EngineOptions{
		Language:       language,
		MinMatch:       s.Config.Compare.MinMatch,
		Threshold:      s.Config.Compare.Threshold,
		TopK:           s.Config.Compare.TopK,
		MaxConcurrent:  s.Config.Compare.MaxConcurrent,
		NGramSize:      s.Config.Compare.NGramSize,
		EnableLSH:      s.Config.Compare.EnableLSH,
		MaxSourceBytes: s.Config.Compare.MaxSourceBytes,
	}
	if minMatch > 0 {
		opt.MinMatch = minMatch
	}
	if threshold > 0 {
		opt.Threshold = threshold
	}
	if topK > 0 {
		opt.TopK = topK
	}
	return opt
}
