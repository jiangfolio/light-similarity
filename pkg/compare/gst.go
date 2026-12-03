package compare

import (
	"sort"

	"github.com/jiangbyte/light-similarity/pkg/tokenize"
)

const krBase uint64 = 257

// Match 一段匹配 tile；落盘前须填 a_file/b_file、文件内 token 下标与源码起止行/列。
type Match struct {
	AFile      string `json:"a_file,omitempty"`
	BFile      string `json:"b_file,omitempty"`
	AStart     int    `json:"a_start"`
	AEnd       int    `json:"a_end"`
	BStart     int    `json:"b_start"`
	BEnd       int    `json:"b_end"`
	Length     int    `json:"length"`
	AStartLine int    `json:"a_start_line,omitempty"`
	AEndLine   int    `json:"a_end_line,omitempty"`
	AStartCol  int    `json:"a_start_col,omitempty"`
	AEndCol    int    `json:"a_end_col,omitempty"`
	BStartLine int    `json:"b_start_line,omitempty"`
	BEndLine   int    `json:"b_end_line,omitempty"`
	BStartCol  int    `json:"b_start_col,omitempty"`
	BEndCol    int    `json:"b_end_col,omitempty"`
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
	MinMatch    int
	OmitMatches bool // 批量场景可省略 tiles
	MaxMatches  int  // >0 时截断 tiles 数量
}

// GST 对 token 流做贪婪字符串铺砖（滚动哈希加速匹配）。
func GST(a, b []tokenize.Token, opt Options) Result {
	return GSTFingerprint(tokenize.Fingerprint(a), tokenize.Fingerprint(b), opt)
}

// GSTFingerprint 对预计算指纹做 GST（避免批量重复 Fingerprint）。
func GSTFingerprint(fa, fb []uint32, opt Options) Result {
	// 1. 参数与空输入
	m := opt.MinMatch
	if m <= 0 {
		m = 12
	}
	if len(fa) == 0 || len(fb) == 0 || len(fa) < m || len(fb) < m {
		return Result{Matches: []Match{}}
	}
	markedA := make([]bool, len(fa))
	markedB := make([]bool, len(fb))
	nextA := make([]int, len(fa)+1)
	nextB := make([]int, len(fb)+1)
	rebuildNext := func(marked []bool, next []int) {
		n := len(marked)
		next[n] = n
		for i := n - 1; i >= 0; i-- {
			if marked[i] {
				next[i] = next[i+1]
			} else {
				next[i] = i
			}
		}
	}
	rebuildNext(markedA, nextA)
	rebuildNext(markedB, nextB)

	var tiles []Match
	pow := powUint64(krBase, uint(m-1))

	// 2. 迭代找最长未标记匹配并标记
	for {
		maxLen := 0
		var candidates []Match

		// 3. 对 B 建长度 m 滚动哈希（跳过已标记起点）
		hashToPos := make(map[uint64][]int)
		if len(fb) >= m {
			for j := nextB[0]; j <= len(fb)-m; j = nextB[j+1] {
				if windowHasMarked(markedB, j, m) {
					continue
				}
				h := rollInit(fb, j, m)
				hashToPos[h] = append(hashToPos[h], j)
			}
		}

		// 4. 扫 A，命中后扩展
		for i := nextA[0]; i <= len(fa)-m; i = nextA[i+1] {
			if windowHasMarked(markedA, i, m) {
				continue
			}
			h := rollInit(fa, i, m)
			bs, ok := hashToPos[h]
			if !ok {
				continue
			}
			for _, j := range bs {
				if windowHasMarked(markedB, j, m) {
					continue
				}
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
			if windowHasMarked(markedA, c.AStart, c.Length) || windowHasMarked(markedB, c.BStart, c.Length) {
				continue
			}
			markRange(markedA, c.AStart, c.AEnd)
			markRange(markedB, c.BStart, c.BEnd)
			if !opt.OmitMatches {
				tiles = append(tiles, c)
			}
			added++
		}
		if added == 0 {
			break
		}
		rebuildNext(markedA, nextA)
		rebuildNext(markedB, nextB)
		_ = pow
	}

	covA, covB := countMarked(markedA), countMarked(markedB)
	sim := 0.0
	den := len(fa) + len(fb)
	if den > 0 {
		sim = float64(covA+covB) / float64(den)
	}
	if !opt.OmitMatches {
		sort.Slice(tiles, func(i, j int) bool {
			if tiles[i].Length != tiles[j].Length {
				return tiles[i].Length > tiles[j].Length
			}
			return tiles[i].AStart < tiles[j].AStart
		})
		if opt.MaxMatches > 0 && len(tiles) > opt.MaxMatches {
			tiles = tiles[:opt.MaxMatches]
		}
	} else {
		tiles = nil
	}
	return Result{Similarity: sim, CoverageA: covA, CoverageB: covB, Matches: tiles}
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

func windowHasMarked(marked []bool, start, length int) bool {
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

func expandMatch(a, b []uint32, ma, mb []bool, ai, bi, m int) (as, ae, bs, be int) {
	as, ae = ai, ai+m
	bs, be = bi, bi+m
	for ae < len(a) && be < len(b) && !ma[ae] && !mb[be] && a[ae] == b[be] {
		ae++
		be++
	}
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

func countMarked(marked []bool) int {
	n := 0
	for _, v := range marked {
		if v {
			n++
		}
	}
	return n
}
