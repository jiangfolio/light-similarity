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

// EngineResult 引擎输出（含提交文件清单供落盘）。
type EngineResult struct {
	Pairs       []PairResult      `json:"pairs"`
	ParseErrors []ParseFailure    `json:"parse_errors,omitempty"`
	Submissions []SubmissionMeta  `json:"submissions,omitempty"`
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
		maxBytes = DefaultMaxSourceBytes
	}
	workers := opt.TokenizeWorkers
	if workers <= 0 {
		workers = opt.MaxConcurrent
	}
	if workers <= 0 {
		workers = DefaultMaxConcurrent
	}
	if workers > len(inputs) && len(inputs) > 0 {
		workers = len(inputs)
	}

	// 1. 并行按提交 Tokenize；记录 FileSpan；结果按原序归并
	type tokOut struct {
		idx  int
		sub  Submission
		meta SubmissionMeta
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
				var spans []FileSpan
				var files []FileMeta
				var errs []ParseFailure
				for _, f := range in.Files {
					path := f.Path
					if path == "" {
						path = "unknown"
					}
					// 正文写入 manifest，供业务前端高亮展示
					meta := FileMeta{Path: path, Bytes: len(f.Content), Content: string(f.Content)}
					if len(f.Content) > maxBytes {
						errs = append(errs, ParseFailure{
							Submission: in.ID, File: path,
							Error: fmt.Sprintf("source too large: %d > %d", len(f.Content), maxBytes),
						})
						files = append(files, meta)
						continue
					}
					fe, err := e.Reg.Resolve(opt.Language, path)
					if err != nil {
						errs = append(errs, ParseFailure{Submission: in.ID, File: path, Error: err.Error()})
						files = append(files, meta)
						continue
					}
					toks, err := fe.Tokenize(path, f.Content)
					if err != nil {
						errs = append(errs, ParseFailure{Submission: in.ID, File: path, Error: err.Error()})
						files = append(files, meta)
						continue
					}
					start := len(merged)
					merged = append(merged, toks...)
					end := len(merged)
					if end > start {
						spans = append(spans, FileSpan{Path: path, Start: start, End: end})
						files = append(files, meta)
					}
				}
				to := tokOut{
					idx:  i,
					errs: errs,
					meta: SubmissionMeta{ID: in.ID, Files: files},
				}
				if len(spans) > 0 && len(merged) > 0 {
					to.ok = true
					to.sub = Submission{ID: in.ID, Tokens: merged, Spans: spans, Files: filesForSpans(spans, files)}
					// meta.Files 保留全部尝试过的文件；sub.Files 仅成功 tokenize 的
					to.meta.Files = files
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
	for to := range outCh {
		byIdx[to.idx] = to
	}
	subs := make([]Submission, 0, len(inputs))
	metas := make([]SubmissionMeta, 0, len(inputs))
	var perrs []ParseFailure
	for i := range byIdx {
		perrs = append(perrs, byIdx[i].errs...)
		if byIdx[i].meta.ID != "" || len(byIdx[i].meta.Files) > 0 {
			metas = append(metas, byIdx[i].meta)
		} else if i < len(inputs) {
			metas = append(metas, SubmissionMeta{ID: inputs[i].ID})
		}
		if byIdx[i].ok {
			subs = append(subs, byIdx[i].sub)
		}
	}

	// 2. 不足两份可比对提交则只返回解析错误与元数据
	if len(subs) < 2 {
		report(Progress{Phase: PhaseDone, SubmissionTotal: len(inputs), SubmissionDone: len(inputs)})
		return EngineResult{Pairs: nil, ParseErrors: perrs, Submissions: metas}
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
	return EngineResult{Pairs: pairs, ParseErrors: perrs, Submissions: metas}
}

// filesForSpans 仅保留成功进入 span 的文件元数据（保持 span 顺序）。
func filesForSpans(spans []FileSpan, all []FileMeta) []FileMeta {
	byPath := make(map[string]FileMeta, len(all))
	for _, f := range all {
		byPath[f.Path] = f
	}
	out := make([]FileMeta, 0, len(spans))
	for _, s := range spans {
		if m, ok := byPath[s.Path]; ok {
			out = append(out, m)
		} else {
			out = append(out, FileMeta{Path: s.Path})
		}
	}
	return out
}
