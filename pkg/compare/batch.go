package compare

import (
	"context"
	"sort"
	"sync"

	"github.com/jiangbyte/light-similarity/pkg/index"
	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Submission 一份提交（可多文件，token 已合并或单文件）。
type Submission struct {
	ID     string
	Tokens []tokenize.Token
}

// PairResult 一对提交的比对结果。
type PairResult struct {
	A          string  `json:"a"`
	B          string  `json:"b"`
	Similarity float64 `json:"similarity"`
	Matches    []Match `json:"matches,omitempty"`
}

// BatchOptions 批量编排参数。
type BatchOptions struct {
	MinMatch      int
	Threshold     float64
	TopK          int
	MaxConcurrent int
	NGramSize     int
	EnableLSH     bool
	MinShared     int
}

// BatchCompare 大批量：部分倒排（+可选 LSH）剪枝后并行 GST，按相似度排序截断 TopK。
func BatchCompare(ctx context.Context, subs []Submission, opt BatchOptions) []PairResult {
	// 1. 参数默认值
	if opt.MinMatch <= 0 {
		opt.MinMatch = 12
	}
	if opt.TopK <= 0 {
		opt.TopK = 100
	}
	if opt.MaxConcurrent <= 0 {
		opt.MaxConcurrent = 8
	}
	if opt.NGramSize <= 0 {
		opt.NGramSize = 5
	}
	if opt.MinShared <= 0 {
		opt.MinShared = 1
	}
	if len(subs) < 2 {
		return nil
	}

	// 2. 建文档与部分倒排
	docs := make([]index.Doc, len(subs))
	for i, s := range subs {
		docs[i] = index.Doc{ID: s.ID, Tokens: s.Tokens}
	}
	pi := index.NewPartialIndex(docs, opt.NGramSize, 0)
	candMap := make(map[[2]int]struct{})
	for _, c := range pi.Candidates(opt.MinShared) {
		candMap[[2]int{c.I, c.J}] = struct{}{}
	}

	// 3. 可选 LSH 并入候选
	if opt.EnableLSH && len(subs) >= 8 {
		fpsList := make([][]uint64, len(subs))
		for i, s := range subs {
			fpsList[i] = index.Fingerprints(s.Tokens, opt.NGramSize)
		}
		lsh := index.NewMinHashLSH(64, 16)
		for _, c := range lsh.CandidatePairs(fpsList) {
			candMap[[2]int{c.I, c.J}] = struct{}{}
		}
	}

	type job struct{ i, j int }
	jobs := make([]job, 0, len(candMap))
	for k := range candMap {
		jobs = append(jobs, job{k[0], k[1]})
	}
	// 无候选时退化为小规模全量（避免空结果误报）
	if len(jobs) == 0 && len(subs) <= 32 {
		for i := 0; i < len(subs); i++ {
			for j := i + 1; j < len(subs); j++ {
				jobs = append(jobs, job{i, j})
			}
		}
	}

	// 4. worker 池并行 GST
	type out struct {
		pr  PairResult
		ok  bool
	}
	outCh := make(chan out, len(jobs))
	jobCh := make(chan job, len(jobs))
	var wg sync.WaitGroup
	workers := opt.MaxConcurrent
	if workers > len(jobs) {
		workers = len(jobs)
	}
	if workers < 1 {
		workers = 1
	}
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobCh {
				select {
				case <-ctx.Done():
					return
				default:
				}
				r := GST(subs[j.i].Tokens, subs[j.j].Tokens, Options{MinMatch: opt.MinMatch})
				if r.Similarity < opt.Threshold {
					outCh <- out{ok: false}
					continue
				}
				outCh <- out{
					ok: true,
					pr: PairResult{
						A:          subs[j.i].ID,
						B:          subs[j.j].ID,
						Similarity: r.Similarity,
						Matches:    r.Matches,
					},
				}
			}
		}()
	}
	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)
	wg.Wait()
	close(outCh)

	// 5. 收集、排序、TopK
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

// CompareTwo 两两精比便捷封装。
func CompareTwo(a, b []tokenize.Token, minMatch int) Result {
	return GST(a, b, Options{MinMatch: minMatch})
}
