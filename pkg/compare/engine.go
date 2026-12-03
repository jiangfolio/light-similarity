package compare

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"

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
	Language          string
	MinMatch          int
	Threshold         float64
	TopK              int
	MaxConcurrent     int // GST worker 并发
	TokenizeWorkers   int // 提交级 tokenize 并发；默认 = MaxConcurrent
	NGramSize         int
	EnableLSH         bool
	MaxSourceBytes    int
	OmitMatches       bool
	MaxMatches        int
	MaxCandidatePairs int
	OnProgress        ProgressFunc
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
	report := func(p Progress) {
		if opt.OnProgress != nil {
			opt.OnProgress(p)
		}
	}

	maxBytes := opt.MaxSourceBytes
	if maxBytes <= 0 {
		maxBytes = 1 << 20
	}
	workers := opt.TokenizeWorkers
	if workers <= 0 {
		workers = opt.MaxConcurrent
	}
	if workers <= 0 {
		workers = 8
	}
	if workers > len(inputs) && len(inputs) > 0 {
		workers = len(inputs)
	}

	// 1. 并行按提交 Tokenize；结果按原序归并，失败记 ParseError
	type tokOut struct {
		idx  int
		sub  Submission
		ok   bool
		errs []ParseFailure
	}
	outCh := make(chan tokOut, len(inputs))
	jobCh := make(chan int, len(inputs))
	var doneCount atomic.Int32
	var wg sync.WaitGroup
	report(Progress{Phase: PhaseTokenize, SubmissionTotal: len(inputs)})
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobCh {
				select {
				case <-ctx.Done():
					return
				default:
				}
				in := inputs[i]
				var merged []tokenize.Token
				var errs []ParseFailure
				okFiles := 0
				for _, f := range in.Files {
					if len(f.Content) > maxBytes {
						errs = append(errs, ParseFailure{
							Submission: in.ID, File: f.Path,
							Error: fmt.Sprintf("source too large: %d > %d", len(f.Content), maxBytes),
						})
						continue
					}
					fe, err := e.Reg.Resolve(opt.Language, f.Path)
					if err != nil {
						errs = append(errs, ParseFailure{Submission: in.ID, File: f.Path, Error: err.Error()})
						continue
					}
					toks, err := fe.Tokenize(f.Path, f.Content)
					if err != nil {
						errs = append(errs, ParseFailure{Submission: in.ID, File: f.Path, Error: err.Error()})
						continue
					}
					merged = append(merged, toks...)
					okFiles++
				}
				to := tokOut{idx: i, errs: errs}
				if okFiles > 0 && len(merged) > 0 {
					to.ok = true
					to.sub = Submission{ID: in.ID, Tokens: merged}
				}
				outCh <- to
				n := int(doneCount.Add(1))
				report(Progress{Phase: PhaseTokenize, SubmissionTotal: len(inputs), SubmissionDone: n})
			}
		}()
	}
	for i := range inputs {
		jobCh <- i
	}
	close(jobCh)
	wg.Wait()
	close(outCh)

	byIdx := make([]tokOut, len(inputs))
	var perrs []ParseFailure
	for to := range outCh {
		byIdx[to.idx] = to
	}
	subs := make([]Submission, 0, len(inputs))
	for i := range byIdx {
		perrs = append(perrs, byIdx[i].errs...)
		if byIdx[i].ok {
			subs = append(subs, byIdx[i].sub)
		}
	}

	// 2. 不足两份可比对提交则只返回解析错误
	if len(subs) < 2 {
		report(Progress{Phase: PhaseDone, SubmissionTotal: len(inputs), SubmissionDone: len(inputs)})
		return EngineResult{Pairs: nil, ParseErrors: perrs}
	}

	// 3. 批量剪枝 + GST（OmitMatches / 候选上限 / 进度回调）
	report(Progress{Phase: PhaseCompare, SubmissionTotal: len(inputs), SubmissionDone: len(inputs)})
	pairs := BatchCompare(ctx, subs, BatchOptions{
		MinMatch:          opt.MinMatch,
		Threshold:         opt.Threshold,
		TopK:              opt.TopK,
		MaxConcurrent:     opt.MaxConcurrent,
		NGramSize:         opt.NGramSize,
		EnableLSH:         opt.EnableLSH,
		OmitMatches:       opt.OmitMatches,
		MaxMatches:        opt.MaxMatches,
		MaxCandidatePairs: opt.MaxCandidatePairs,
		OnProgress: func(pairDone, pairTotal int) {
			report(Progress{
				Phase:           PhaseCompare,
				SubmissionTotal: len(inputs),
				SubmissionDone:  len(inputs),
				PairTotal:       pairTotal,
				PairDone:        pairDone,
			})
		},
	})
	report(Progress{
		Phase:           PhaseDone,
		SubmissionTotal: len(inputs),
		SubmissionDone:  len(inputs),
		PairDone:        len(pairs),
	})
	return EngineResult{Pairs: pairs, ParseErrors: perrs}
}
