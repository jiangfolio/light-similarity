package index

import (
	"math"
	"sort"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

// Bag 结构 token 多重集（按全局频次排序后的稀有前缀用于部分倒排）。
type Bag struct {
	ID     string
	Tokens []uint32 // 指纹序列（有序出现，建 bag 时再排序）
	Sorted []uint32 // 按全局 df 升序排列的唯一/多重 token（用于前缀）
	Size   int
}

// PrefixLen 部分倒排前缀长度：|b| - ceil(θ·|b|) + 1。
func PrefixLen(bagSize int, theta float64) int {
	if bagSize <= 0 {
		return 0
	}
	if theta <= 0 {
		theta = 0.3
	}
	if theta > 1 {
		theta = 1
	}
	need := int(math.Ceil(theta * float64(bagSize)))
	p := bagSize - need + 1
	if p < 1 {
		p = 1
	}
	if p > bagSize {
		p = bagSize
	}
	return p
}

// CanMeetThreshold Size filter：min(|A|,|B|) >= ceil(θ·max(|A|,|B|))。
func CanMeetThreshold(sizeA, sizeB int, theta float64) bool {
	if sizeA <= 0 || sizeB <= 0 {
		return false
	}
	if theta <= 0 {
		theta = 0.3
	}
	mx := sizeA
	if sizeB > mx {
		mx = sizeB
	}
	mn := sizeA
	if sizeB < mn {
		mn = sizeB
	}
	need := int(math.Ceil(theta * float64(mx)))
	return mn >= need
}

// OverlapUpperBound 已共享 overlap 个 token、剩余两侧各 remA/remB 时可达到的 overlap 上界。
func OverlapUpperBound(overlap, remA, remB int) int {
	extra := remA
	if remB < extra {
		extra = remB
	}
	return overlap + extra
}

// NeedOverlap ceil(θ·max(|A|,|B|))。
func NeedOverlap(sizeA, sizeB int, theta float64) int {
	mx := sizeA
	if sizeB > mx {
		mx = sizeB
	}
	if theta <= 0 {
		theta = 0.3
	}
	return int(math.Ceil(theta * float64(mx)))
}

// PartialIndexSCC θ 驱动的部分倒排索引。
type PartialIndexSCC struct {
	Theta   float64
	bags    []Bag
	posting map[uint32][]int
	df      map[uint32]int
}

// NewPartialIndexSCC 用结构 token 指纹建部分倒排。
func NewPartialIndexSCC(docs []Doc, theta float64) *PartialIndexSCC {
	if theta <= 0 {
		theta = 0.3
	}
	pi := &PartialIndexSCC{
		Theta:   theta,
		bags:    make([]Bag, len(docs)),
		posting: make(map[uint32][]int),
		df:      make(map[uint32]int),
	}
	// 1. 提取每文档指纹 bag，统计全局 df（按唯一 token）
	for i, d := range docs {
		fp := tokenize.Fingerprint(d.Tokens)
		pi.bags[i] = Bag{ID: d.ID, Tokens: fp, Size: len(fp)}
		seen := make(map[uint32]struct{}, len(fp))
		for _, t := range fp {
			if _, ok := seen[t]; ok {
				continue
			}
			seen[t] = struct{}{}
			pi.df[t]++
		}
	}
	// 2. 每文档按 df 升序排序（多重集：保留重复，按 token 的 df 排序）
	for i := range pi.bags {
		sorted := append([]uint32(nil), pi.bags[i].Tokens...)
		sort.SliceStable(sorted, func(a, b int) bool {
			da, db := pi.df[sorted[a]], pi.df[sorted[b]]
			if da != db {
				return da < db
			}
			return sorted[a] < sorted[b]
		})
		pi.bags[i].Sorted = sorted
		pref := PrefixLen(len(sorted), theta)
		seenIdx := make(map[uint32]struct{}, pref)
		for _, t := range sorted[:pref] {
			if _, ok := seenIdx[t]; ok {
				continue
			}
			seenIdx[t] = struct{}{}
			pi.posting[t] = append(pi.posting[t], i)
		}
	}
	return pi
}

// Candidates 检索候选对，并用 size + position 上界过滤。
func (pi *PartialIndexSCC) Candidates() []CandidatePair {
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
	for k, shared := range counts {
		sa, sb := pi.bags[k.a].Size, pi.bags[k.b].Size
		if !CanMeetThreshold(sa, sb, pi.Theta) {
			continue
		}
		need := NeedOverlap(sa, sb, pi.Theta)
		// 粗上界：已共享前缀命中数 + 剩余较短侧长度
		remA := sa - shared
		if remA < 0 {
			remA = 0
		}
		remB := sb - shared
		if remB < 0 {
			remB = 0
		}
		if OverlapUpperBound(shared, remA, remB) < need {
			continue
		}
		out = append(out, CandidatePair{I: k.a, J: k.b, Shared: shared})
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

// Bags 只读。
func (pi *PartialIndexSCC) Bags() []Bag { return pi.bags }
