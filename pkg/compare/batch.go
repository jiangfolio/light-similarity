package compare

import (
	"context"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/jiangbyte/light-similarity/pkg/index"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Submission 一份提交（含合并 token 与文件区间）。
type Submission struct {
	ID     string
	Tokens []tokenize.Token
	Spans  []FileSpan
	Files  []FileMeta
}

// PairResult 一对提交的比对结果（双方文件地址必填）。
type PairResult struct {
	A          string   `json:"a"`
	B          string   `json:"b"`
	AFiles     []string `json:"a_files"`
	BFiles     []string `json:"b_files"`
	Similarity float64  `json:"similarity"`
	Matches    []Match  `json:"matches,omitempty"`
}

// BatchOptions 批量编排参数。
type BatchOptions struct {
	MinMatch          int
	Threshold         float64
	TopK              int
	MaxConcurrent     int
	NGramSize         int
	EnableLSH         bool
	OmitMatches       bool
	MaxMatches        int
	MaxCandidatePairs int // 候选过多时按 Shared 截断后再 GST；0=默认 50000
	OnProgress        func(pairDone, pairTotal int)
}

// BatchCompare 大批量：部分倒排（+可选 LSH 补强）→ 预筛 → 并行 GST。
func BatchCompare(ctx context.Context, subs []Submission, opt BatchOptions) []PairResult {
	// 1. 补齐未传参数后校验规模
	opt = applyBatchDefaults(opt)
	if len(subs) < 2 {
		return nil
	}

	// 2. 并行预计算指纹 / n-gram
	fps := make([][]uint32, len(subs))
	ngrams := make([][]uint64, len(subs))
	docs := make([]index.Doc, len(subs))
	fpWorkers := opt.MaxConcurrent
	if fpWorkers > len(subs) {
		fpWorkers = len(subs)
	}
	if fpWorkers < 1 {
		fpWorkers = 1
	}
	fpCh := make(chan int, len(subs))
	var fpWg sync.WaitGroup
	for w := 0; w < fpWorkers; w++ {
		fpWg.Add(1)
		go func() {
			defer fpWg.Done()
			for i := range fpCh {
				fps[i] = tokenize.Fingerprint(subs[i].Tokens)
				ngrams[i] = FingerprintsOf(fps[i], opt.NGramSize)
				docs[i] = index.Doc{ID: subs[i].ID, Tokens: subs[i].Tokens}
			}
		}()
	}
	for i := range subs {
		fpCh <- i
	}
	close(fpCh)
	fpWg.Wait()

	// 3. θ 部分倒排，保留 Shared 以便截断
	scc := index.NewPartialIndexSCC(docs, opt.Threshold)
	type cand struct {
		i, j   int
		shared int
	}
	candMap := make(map[[2]int]int) // key -> shared
	for _, c := range scc.Candidates() {
		k := [2]int{c.I, c.J}
		if c.Shared > candMap[k] {
			candMap[k] = c.Shared
		}
	}

	// 4. 大 N 且 EnableLSH：召回补强（仍过 size filter）
	if opt.EnableLSH && len(subs) >= 8 {
		lsh := index.NewMinHashLSH(64, 16)
		for _, c := range lsh.CandidatePairs(ngrams) {
			if !index.CanMeetThreshold(len(fps[c.I]), len(fps[c.J]), opt.Threshold) {
				continue
			}
			k := [2]int{c.I, c.J}
			if c.Shared > candMap[k] {
				candMap[k] = c.Shared
			} else if _, ok := candMap[k]; !ok {
				candMap[k] = c.Shared
			}
		}
	}

	cands := make([]cand, 0, len(candMap))
	for k, shared := range candMap {
		cands = append(cands, cand{i: k[0], j: k[1], shared: shared})
	}

	// 5. 无候选兜底：小 N 全量；大 N 强制 LSH，禁止静默空
	if len(cands) == 0 {
		if len(subs) <= 32 {
			for i := 0; i < len(subs); i++ {
				for j := i + 1; j < len(subs); j++ {
					if index.CanMeetThreshold(len(fps[i]), len(fps[j]), opt.Threshold) {
						cands = append(cands, cand{i: i, j: j, shared: 0})
					}
				}
			}
		} else {
			lsh := index.NewMinHashLSH(64, 16)
			for _, c := range lsh.CandidatePairs(ngrams) {
				if index.CanMeetThreshold(len(fps[c.I]), len(fps[c.J]), opt.Threshold) {
					cands = append(cands, cand{i: c.I, j: c.J, shared: c.Shared})
				}
			}
		}
	}

	// 6. 候选过多时按 Shared 降序截断，避免 O(N²) 灌爆 GST
	if len(cands) > opt.MaxCandidatePairs {
		sort.Slice(cands, func(a, b int) bool {
			if cands[a].shared != cands[b].shared {
				return cands[a].shared > cands[b].shared
			}
			if cands[a].i != cands[b].i {
				return cands[a].i < cands[b].i
			}
			return cands[a].j < cands[b].j
		})
		cands = cands[:opt.MaxCandidatePairs]
	}

	jobs := make([][2]int, len(cands))
	for i, c := range cands {
		jobs[i] = [2]int{c.i, c.j}
	}

	// 7. worker 池：预筛 + GST
	type out struct {
		pr PairResult
		ok bool
	}
	outCh := make(chan out, len(jobs))
	jobCh := make(chan [2]int, len(jobs))
	var wg sync.WaitGroup
	var pairDone atomic.Int32
	workers := opt.MaxConcurrent
	if workers > len(jobs) {
		workers = len(jobs)
	}
	if workers < 1 {
		workers = 1
	}
	gstOpt := Options{MinMatch: opt.MinMatch, OmitMatches: opt.OmitMatches, MaxMatches: opt.MaxMatches}
	reportPair := func() {
		if opt.OnProgress != nil {
			opt.OnProgress(int(pairDone.Add(1)), len(jobs))
		} else {
			pairDone.Add(1)
		}
	}
	if opt.OnProgress != nil {
		opt.OnProgress(0, len(jobs))
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for pair := range jobCh {
				select {
				case <-ctx.Done():
					return
				default:
				}
				i, j := pair[0], pair[1]
				if !PassPrefilter(ngrams[i], ngrams[j], opt.Threshold) {
					outCh <- out{ok: false}
					reportPair()
					continue
				}
				r := GSTFingerprint(fps[i], fps[j], gstOpt)
				if r.Similarity < opt.Threshold {
					outCh <- out{ok: false}
					reportPair()
					continue
				}
				// 映射为文件内下标 + 源码行列，并附带双方文件列表
				outCh <- out{ok: true, pr: PairResult{
					A: subs[i].ID, B: subs[j].ID,
					AFiles: FilePaths(subs[i].Files), BFiles: FilePaths(subs[j].Files),
					Similarity: r.Similarity,
					Matches: RemapMatches(r.Matches,
						subs[i].Tokens, subs[j].Tokens,
						subs[i].Spans, subs[j].Spans),
				}}
				reportPair()
			}
		}()
	}
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)
	wg.Wait()
	close(outCh)

	results := make([]PairResult, 0)
	for o := range outCh {
		if o.ok {
			results = append(results, o.pr)
		}
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Similarity != results[j].Similarity {
			return results[i].Similarity > results[j].Similarity
		}
		if results[i].A != results[j].A {
			return results[i].A < results[j].A
		}
		return results[i].B < results[j].B
	})
	if len(results) > opt.TopK {
		results = results[:opt.TopK]
	}
	return results
}

// CompareTwo 两两精比。
func CompareTwo(a, b []tokenize.Token, minMatch int) Result {
	return GST(a, b, Options{MinMatch: minMatch})
}
