package compare

// NGramJaccard 两边 n-gram 指纹集合的 Jaccard（按集合去重）；空集返回 0。
func NGramJaccard(a, b []uint64) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	// 1. 建集合，避免重复 n-gram 把交集按多重集放大（会导致 union 失真甚至为负）
	sa := make(map[uint64]struct{}, len(a))
	for _, x := range a {
		sa[x] = struct{}{}
	}
	sb := make(map[uint64]struct{}, len(b))
	for _, x := range b {
		sb[x] = struct{}{}
	}
	// 2. 集合交集 / 并集
	inter := 0
	for x := range sb {
		if _, ok := sa[x]; ok {
			inter++
		}
	}
	union := len(sa) + len(sb) - inter
	if union <= 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// PassPrefilter 松阈值预筛：Jaccard >= max(0.05, θ*0.4)；过低则跳过 GST。
func PassPrefilter(fpsA, fpsB []uint64, theta float64) bool {
	j := NGramJaccard(fpsA, fpsB)
	floor := 0.05
	if theta > 0 {
		if t := theta * 0.4; t > floor {
			floor = t
		}
	}
	return j >= floor
}

// FingerprintsOf 对已有 token 指纹序列做 n-gram 滚动哈希。
func FingerprintsOf(tokens []uint32, n int) []uint64 {
	if n <= 0 {
		n = 5
	}
	if len(tokens) < n {
		return nil
	}
	const base uint64 = 257
	pow := uint64(1)
	for i := 0; i < n-1; i++ {
		pow *= base
	}
	out := make([]uint64, 0, len(tokens)-n+1)
	var h uint64
	for i := 0; i < n; i++ {
		h = h*base + uint64(tokens[i])
	}
	out = append(out, h)
	for i := n; i < len(tokens); i++ {
		h = (h-uint64(tokens[i-n])*pow)*base + uint64(tokens[i])
		out = append(out, h)
	}
	return out
}
