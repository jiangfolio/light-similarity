package index

import (
	"sort"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Doc 一份已 tokenization 的提交。
type Doc struct {
	ID     string
	Tokens []tokenize.Token
	FP     []uint32 // 可选；空则按 Tokens 现算
}

// Fingerprints 提取长度为 n 的 n-gram 滚动哈希（用于倒排剪枝）。
func Fingerprints(tokens []tokenize.Token, n int) []uint64 {
	if n <= 0 {
		n = 5
	}
	fp := tokenize.Fingerprint(tokens)
	if len(fp) < n {
		return nil
	}
	const base uint64 = 257
	pow := uint64(1)
	for i := 0; i < n-1; i++ {
		pow *= base
	}
	out := make([]uint64, 0, len(fp)-n+1)
	var h uint64
	for i := 0; i < n; i++ {
		h = h*base + uint64(fp[i])
	}
	out = append(out, h)
	for i := n; i < len(fp); i++ {
		h = (h-uint64(fp[i-n])*pow)*base + uint64(fp[i])
		out = append(out, h)
	}
	return out
}

// PartialIndex SourcererCC 风格部分倒排：按指纹稀有度排序，只索引前缀部分。
type PartialIndex struct {
	NGram     int
	PrefixLen int // 每文档取最稀有的前 K 个指纹入索引；0 表示用全部去重指纹的一半
	posting   map[uint64][]int
	docs      []Doc
	fps       [][]uint64
}

// NewPartialIndex 构建部分倒排索引。
func NewPartialIndex(docs []Doc, ngram, prefixLen int) *PartialIndex {
	if ngram <= 0 {
		ngram = 5
	}
	pi := &PartialIndex{
		NGram:     ngram,
		PrefixLen: prefixLen,
		posting:   make(map[uint64][]int),
		docs:      docs,
		fps:       make([][]uint64, len(docs)),
	}
	// 1. 提取每文档 n-gram 指纹并统计全局 df
	df := make(map[uint64]int)
	for i, d := range docs {
		fp := Fingerprints(d.Tokens, ngram)
		// 去重用于 df
		seen := make(map[uint64]struct{}, len(fp))
		uniq := make([]uint64, 0, len(fp))
		for _, h := range fp {
			if _, ok := seen[h]; ok {
				continue
			}
			seen[h] = struct{}{}
			uniq = append(uniq, h)
			df[h]++
		}
		pi.fps[i] = uniq
	}
	// 2. 每文档按稀有度（df 升序）取前缀写入 posting
	for i, uniq := range pi.fps {
		sorted := append([]uint64(nil), uniq...)
		sort.Slice(sorted, func(a, b int) bool {
			if df[sorted[a]] != df[sorted[b]] {
				return df[sorted[a]] < df[sorted[b]]
			}
			return sorted[a] < sorted[b]
		})
		k := prefixLen
		if k <= 0 {
			k = len(sorted) / 2
			if k < 1 && len(sorted) > 0 {
				k = 1
			}
		}
		if k > len(sorted) {
			k = len(sorted)
		}
		for _, h := range sorted[:k] {
			pi.posting[h] = append(pi.posting[h], i)
		}
	}
	return pi
}

// CandidatePair 候选文档下标对（i < j）。
type CandidatePair struct {
	I, J   int
	Shared int
}

// Candidates 收集共享足够前缀指纹的文档对。
func (pi *PartialIndex) Candidates(minShared int) []CandidatePair {
	if minShared <= 0 {
		minShared = 1
	}
	type key struct{ a, b int }
	counts := make(map[key]int)
	for _, posts := range pi.posting {
		for i := 0; i < len(posts); i++ {
			for j := i + 1; j < len(posts); j++ {
				a, b := posts[i], posts[j]
				if a > b {
					a, b = b, a
				}
				counts[key{a, b}]++
			}
		}
	}
	out := make([]CandidatePair, 0, len(counts))
	for k, c := range counts {
		if c >= minShared {
			out = append(out, CandidatePair{I: k.a, J: k.b, Shared: c})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Shared != out[j].Shared {
			return out[i].Shared > out[j].Shared
		}
		if out[i].I != out[j].I {
			return out[i].I < out[j].I
		}
		return out[i].J < out[j].J
	})
	return out
}

// Docs 返回索引中的文档切片（只读语义）。
func (pi *PartialIndex) Docs() []Doc {
	return pi.docs
}
