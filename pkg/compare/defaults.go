package compare

// 引擎参数默认值：请求未传时使用；不进 yaml。
const (
	DefaultMinMatch          = 12
	DefaultThreshold         = 0.3
	DefaultTopK              = 100
	DefaultMaxConcurrent     = 8
	DefaultNGramSize         = 5
	DefaultMaxCandidatePairs = 50000
	DefaultMaxSourceBytes    = 1 << 20
	DefaultOmitMatchesBatch  = true
)

// DefaultEngineOptions 返回引擎侧默认参数（EnableLSH 默认开；OmitMatches 由调用方按同步/批量决定）。
func DefaultEngineOptions() EngineOptions {
	return EngineOptions{
		MinMatch:          DefaultMinMatch,
		Threshold:         DefaultThreshold,
		TopK:              DefaultTopK,
		MaxConcurrent:     DefaultMaxConcurrent,
		NGramSize:         DefaultNGramSize,
		EnableLSH:         true,
		MaxSourceBytes:    DefaultMaxSourceBytes,
		MaxCandidatePairs: DefaultMaxCandidatePairs,
	}
}

// applyBatchDefaults 填充 BatchOptions 中未显式设置的项。
func applyBatchDefaults(opt BatchOptions) BatchOptions {
	// 1. 数值类：<=0 视为未设置，填入默认
	if opt.MinMatch <= 0 {
		opt.MinMatch = DefaultMinMatch
	}
	if opt.TopK <= 0 {
		opt.TopK = DefaultTopK
	}
	if opt.MaxConcurrent <= 0 {
		opt.MaxConcurrent = DefaultMaxConcurrent
	}
	if opt.NGramSize <= 0 {
		opt.NGramSize = DefaultNGramSize
	}
	if opt.Threshold <= 0 {
		opt.Threshold = DefaultThreshold
	}
	if opt.MaxCandidatePairs <= 0 {
		opt.MaxCandidatePairs = DefaultMaxCandidatePairs
	}
	return opt
}
