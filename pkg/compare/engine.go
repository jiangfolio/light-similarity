package compare

import (
	"context"
	"fmt"

	"github.com/jiangbyte/light-similarity/pkg/lang"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// FileInput 单文件输入。
type FileInput struct {
	Path    string
	Content []byte
}

// SubmissionInput 提交输入。
type SubmissionInput struct {
	ID    string
	Files []FileInput
}

// ParseFailure 单文件解析失败，不拖垮整批。
type ParseFailure struct {
	Submission string `json:"submission"`
	File       string `json:"file"`
	Error      string `json:"error"`
}

// EngineOptions 引擎运行参数。
type EngineOptions struct {
	Language      string
	MinMatch      int
	Threshold     float64
	TopK          int
	MaxConcurrent int
	NGramSize     int
	EnableLSH     bool
	MaxSourceBytes int
}

// EngineResult 引擎输出。
type EngineResult struct {
	Pairs       []PairResult   `json:"pairs"`
	ParseErrors []ParseFailure `json:"parse_errors,omitempty"`
}

// Engine 解析 + 批量比对编排。
type Engine struct {
	Reg *lang.Registry
}

// NewEngine 创建引擎。
func NewEngine(reg *lang.Registry) *Engine {
	if reg == nil {
		reg = lang.Default()
	}
	return &Engine{Reg: reg}
}

// Run 对提交集做 tokenization 与批量比对。
func (e *Engine) Run(ctx context.Context, inputs []SubmissionInput, opt EngineOptions) EngineResult {
	// 1. 解析每份提交；失败记 ParseError，跳过该文件
	subs := make([]Submission, 0, len(inputs))
	var perrs []ParseFailure
	maxBytes := opt.MaxSourceBytes
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	for _, in := range inputs {
		var merged []tokenize.Token
		okFiles := 0
		for _, f := range in.Files {
			if len(f.Content) > maxBytes {
				perrs = append(perrs, ParseFailure{
					Submission: in.ID, File: f.Path,
					Error: fmt.Sprintf("source too large: %d > %d", len(f.Content), maxBytes),
				})
				continue
			}
			fe, err := e.Reg.Resolve(opt.Language, f.Path)
			if err != nil {
				perrs = append(perrs, ParseFailure{Submission: in.ID, File: f.Path, Error: err.Error()})
				continue
			}
			toks, err := fe.Tokenize(f.Path, f.Content)
			if err != nil {
				perrs = append(perrs, ParseFailure{Submission: in.ID, File: f.Path, Error: err.Error()})
				continue
			}
			merged = append(merged, toks...)
			okFiles++
		}
		if okFiles == 0 || len(merged) == 0 {
			continue
		}
		subs = append(subs, Submission{ID: in.ID, Tokens: merged})
	}

	// 2. 不足两份可比对提交则只返回解析错误
	if len(subs) < 2 {
		return EngineResult{Pairs: nil, ParseErrors: perrs}
	}

	// 3. 批量剪枝 + GST
	pairs := BatchCompare(ctx, subs, BatchOptions{
		MinMatch:      opt.MinMatch,
		Threshold:     opt.Threshold,
		TopK:          opt.TopK,
		MaxConcurrent: opt.MaxConcurrent,
		NGramSize:     opt.NGramSize,
		EnableLSH:     opt.EnableLSH,
	})
	return EngineResult{Pairs: pairs, ParseErrors: perrs}
}
