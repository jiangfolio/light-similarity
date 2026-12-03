package svc

import (
	"testing"

	"github.com/jiangbyte/light-similarity/internal/config"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/compare"
)

func TestBuildEngineOptOverrides(t *testing.T) {
	s := &ServiceContext{Config: config.Config{}}
	s.Config.Compare.MaxSourceBytes = 1024

	// 1. 同步默认：OmitMatches=false，其余走代码默认
	opt := s.BuildEngineOpt(false, types.CompareParams{})
	if opt.OmitMatches || !opt.EnableLSH || opt.MinMatch != compare.DefaultMinMatch || opt.MaxConcurrent != compare.DefaultMaxConcurrent {
		t.Fatalf("sync defaults: %+v", opt)
	}
	if opt.MaxSourceBytes != 1024 {
		t.Fatalf("MaxSourceBytes from config: %+v", opt)
	}

	// 2. 批量默认：OmitMatches 走代码 true
	opt = s.BuildEngineOpt(true, types.CompareParams{})
	if !opt.OmitMatches {
		t.Fatal("batch should omit matches by default")
	}

	// 3. 数值与布尔覆盖（含显式 false enable_lsh）
	f := false
	om := false
	opt = s.BuildEngineOpt(true, types.CompareParams{
		MinMatch: 9, Threshold: 0.5, TopK: 20, Workers: 4,
		TokenizeWorkers: 2, NGramSize: 7, MaxCandidatePairs: 100,
		MaxMatches: 3, EnableLSH: &f, OmitMatches: &om,
	})
	if opt.MinMatch != 9 || opt.Threshold != 0.5 || opt.TopK != 20 {
		t.Fatalf("numeric override: %+v", opt)
	}
	if opt.MaxConcurrent != 4 || opt.TokenizeWorkers != 2 || opt.NGramSize != 7 {
		t.Fatalf("workers/ngram: %+v", opt)
	}
	if opt.MaxCandidatePairs != 100 || opt.MaxMatches != 3 {
		t.Fatalf("caps: %+v", opt)
	}
	if opt.EnableLSH || opt.OmitMatches {
		t.Fatalf("bool explicit false: %+v", opt)
	}
}
