package compare

import (
	"sort"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

const (
	// 滚动哈希基数与模（64 位无符号溢出自然模 2^64）
	krBase uint64 = 257
)

// Match 一段匹配 tile：双方 token 下标闭开区间，以及可选源码区间。
type Match struct {
	AStart int `json:"a_start"`
	AEnd   int `json:"a_end"`
	BStart int `json:"b_start"`
	BEnd   int `json:"b_end"`
	Length int `json:"length"`
}

// Result 两两比对结果。
type Result struct {
	Similarity float64 `json:"similarity"`
	CoverageA  int     `json:"coverage_a"`
	CoverageB  int     `json:"coverage_b"`
	Matches    []Match `json:"matches"`
}

// Options GST 参数。
type Options struct {
	MinMatch int // 最小匹配长度 M，默认 12
}

// GST 对两份结构 token 流做 Greedy String Tiling + Karp–Rabin。
// 实现参考 Wise 1993 / JPlag：滚动哈希找长度≥M 的候选，验证后尽量扩展，标记 tile，迭代至无新匹配。
func GST(a, b []tokenize.Token, opt Options) Result {
	// 1. 归一化参数与空输入短路
	m := opt.MinMatch
	if m <= 0 {
		m = 12
	}
	if len(a) == 0 || len(b) == 0 || len(a) < m || len(b) < m {
		return Result{Matches: []Match{}}
	}

	fa := tokenize.Fingerprint(a)
	fb := tokenize.Fingerprint(b)
	markedA := make([]bool, len(fa))
	markedB := make([]bool, len(fb))

	var tiles []Match

	// 2. 迭代：每轮找当前最长的未标记匹配集合并标记
	for {
		maxLen := 0
		var candidates []Match

		// 3. 对 B 建长度 m 的滚动哈希表（仅未标记窗口）
		pow := powUint64(krBase, uint(m-1))
		hashToPos := buildKRIndex(fb, markedB, m, pow)

		// 4. 扫 A 的未标记窗口，哈希命中后验证并尽量向两端扩展
		if len(fa) >= m {
			h := rollInit(fa, 0, m)
			for i := 0; i <= len(fa)-m; i++ {
				if i > 0 {
					h = rollUpdate(h, fa[i-1], fa[i+m-1], pow)
				}
				if windowMarked(markedA, i, m) {
					continue
				}
				bs, ok := hashToPos[h]
				if !ok {
					continue
				}
				for _, j := range bs {
					if windowMarked(markedB, j, m) {
						continue
					}
					// 验证哈希并扩展
					if !equalWindow(fa, fb, i, j, m) {
						continue
					}
					as, ae, bs2, be := expandMatch(fa, fb, markedA, markedB, i, j, m)
					L := ae - as
					if L < m {
						continue
					}
					if L > maxLen {
						maxLen = L
						candidates = candidates[:0]
						candidates = append(candidates, Match{AStart: as, AEnd: ae, BStart: bs2, BEnd: be, Length: L})
					} else if L == maxLen {
						candidates = append(candidates, Match{AStart: as, AEnd: ae, BStart: bs2, BEnd: be, Length: L})
					}
				}
			}
		}

		// 5. 本轮无更长匹配则结束；否则按不重叠贪心标记
		if maxLen < m || len(candidates) == 0 {
			break
		}
		sort.Slice(candidates, func(i, j int) bool {
			if candidates[i].Length != candidates[j].Length {
				return candidates[i].Length > candidates[j].Length
			}
			return candidates[i].AStart < candidates[j].AStart
		})
		added := 0
		for _, c := range candidates {
			if windowMarked(markedA, c.AStart, c.Length) || windowMarked(markedB, c.BStart, c.Length) {
				continue
			}
			markRange(markedA, c.AStart, c.AEnd)
			markRange(markedB, c.BStart, c.BEnd)
			tiles = append(tiles, c)
			added++
		}
		if added == 0 {
			break
		}
	}

	// 6. 覆盖度与 Dice 相似度
	covA, covB := 0, 0
	for _, v := range markedA {
		if v {
			covA++
		}
	}
	for _, v := range markedB {
		if v {
			covB++
		}
	}
	// Dice：sim = 2 * coverage / (|A|+|B|)；两侧标记长度应一致，用 covA+covB 等价
	sim := 0.0
	den := len(fa) + len(fb)
	if den > 0 {
		sim = float64(covA+covB) / float64(den)
	}
	sort.Slice(tiles, func(i, j int) bool {
		if tiles[i].Length != tiles[j].Length {
			return tiles[i].Length > tiles[j].Length
		}
		return tiles[i].AStart < tiles[j].AStart
	})
	return Result{
		Similarity: sim,
		CoverageA:  covA,
		CoverageB:  covB,
		Matches:    tiles,
	}
}

func powUint64(base uint64, exp uint) uint64 {
	r := uint64(1)
	for i := uint(0); i < exp; i++ {
		r *= base
	}
	return r
}

func rollInit(seq []uint32, start, m int) uint64 {
	var h uint64
	for i := 0; i < m; i++ {
		h = h*krBase + uint64(seq[start+i])
	}
	return h
}

func rollUpdate(h uint64, out, in uint32, pow uint64) uint64 {
	return (h-uint64(out)*pow)*krBase + uint64(in)
}

func buildKRIndex(seq []uint32, marked []bool, m int, pow uint64) map[uint64][]int {
	idx := make(map[uint64][]int)
	if len(seq) < m {
		return idx
	}
	h := rollInit(seq, 0, m)
	for i := 0; i <= len(seq)-m; i++ {
		if i > 0 {
			h = rollUpdate(h, seq[i-1], seq[i+m-1], pow)
		}
		if windowMarked(marked, i, m) {
			continue
		}
		idx[h] = append(idx[h], i)
	}
	return idx
}

func windowMarked(marked []bool, start, length int) bool {
	end := start + length
	if end > len(marked) {
		end = len(marked)
	}
	for i := start; i < end; i++ {
		if marked[i] {
			return true
		}
	}
	return false
}

func equalWindow(a, b []uint32, ai, bi, m int) bool {
	for k := 0; k < m; k++ {
		if a[ai+k] != b[bi+k] {
			return false
		}
	}
	return true
}

// expandMatch 从已验证的长度 m 窗口向两端扩展，跳过已标记位置。
func expandMatch(a, b []uint32, ma, mb []bool, ai, bi, m int) (as, ae, bs, be int) {
	as, ae = ai, ai+m
	bs, be = bi, bi+m
	// 向右
	for ae < len(a) && be < len(b) && !ma[ae] && !mb[be] && a[ae] == b[be] {
		ae++
		be++
	}
	// 向左
	for as > 0 && bs > 0 && !ma[as-1] && !mb[bs-1] && a[as-1] == b[bs-1] {
		as--
		bs--
	}
	return as, ae, bs, be
}

func markRange(marked []bool, start, end int) {
	for i := start; i < end && i < len(marked); i++ {
		marked[i] = true
	}
}
