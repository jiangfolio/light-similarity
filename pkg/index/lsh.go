package index

import (
	"hash/fnv"
	"sort"
)

// MinHashLSH 粗筛：对 n-gram 指纹集做 MinHash，再按 band 分桶。
type MinHashLSH struct {
	NumHash int
	Bands   int
	Rows    int // NumHash / Bands
	seeds   []uint64
}

// NewMinHashLSH 创建 LSH；numHash 建议为 bands*rows。
func NewMinHashLSH(numHash, bands int) *MinHashLSH {
	if numHash <= 0 {
		numHash = 64
	}
	if bands <= 0 {
		bands = 16
	}
	rows := numHash / bands
	if rows < 1 {
		rows = 1
		bands = numHash
	}
	numHash = bands * rows
	seeds := make([]uint64, numHash)
	for i := range seeds {
		seeds[i] = uint64(i)*0x9e3779b97f4a7c15 + 0x85ebca6b
	}
	return &MinHashLSH{NumHash: numHash, Bands: bands, Rows: rows, seeds: seeds}
}

func (l *MinHashLSH) signature(fps []uint64) []uint64 {
	sig := make([]uint64, l.NumHash)
	for i := range sig {
		sig[i] = ^uint64(0)
	}
	if len(fps) == 0 {
		return sig
	}
	for _, fp := range fps {
		for i, seed := range l.seeds {
			h := mix64(fp ^ seed)
			if h < sig[i] {
				sig[i] = h
			}
		}
	}
	return sig
}

func mix64(x uint64) uint64 {
	x ^= x >> 33
	x *= 0xff51afd7ed558ccd
	x ^= x >> 33
	x *= 0xc4ceb9fe1a85ec53
	x ^= x >> 33
	return x
}

func bandKey(sig []uint64, band, rows int) uint64 {
	h := fnv.New64a()
	start := band * rows
	end := start + rows
	var buf [8]byte
	for i := start; i < end && i < len(sig); i++ {
		v := sig[i]
		buf[0] = byte(v)
		buf[1] = byte(v >> 8)
		buf[2] = byte(v >> 16)
		buf[3] = byte(v >> 24)
		buf[4] = byte(v >> 32)
		buf[5] = byte(v >> 40)
		buf[6] = byte(v >> 48)
		buf[7] = byte(v >> 56)
		_, _ = h.Write(buf[:])
	}
	return h.Sum64()
}

// CandidatePairs 用 LSH 粗筛候选对（再与部分倒排结果可取并集）。
func (l *MinHashLSH) CandidatePairs(fpsList [][]uint64) []CandidatePair {
	type key struct{ a, b int }
	seen := make(map[key]struct{})
	buckets := make([]map[uint64][]int, l.Bands)
	for b := 0; b < l.Bands; b++ {
		buckets[b] = make(map[uint64][]int)
	}
	for i, fps := range fpsList {
		sig := l.signature(fps)
		for b := 0; b < l.Bands; b++ {
			k := bandKey(sig, b, l.Rows)
			buckets[b][k] = append(buckets[b][k], i)
		}
	}
	for b := 0; b < l.Bands; b++ {
		for _, ids := range buckets[b] {
			for i := 0; i < len(ids); i++ {
				for j := i + 1; j < len(ids); j++ {
					a, c := ids[i], ids[j]
					if a > c {
						a, c = c, a
					}
					seen[key{a, c}] = struct{}{}
				}
			}
		}
	}
	out := make([]CandidatePair, 0, len(seen))
	for k := range seen {
		out = append(out, CandidatePair{I: k.a, J: k.b, Shared: 1})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].I != out[j].I {
			return out[i].I < out[j].I
		}
		return out[i].J < out[j].J
	})
	return out
}
