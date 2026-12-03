package compare

import "testing"

func TestNGramJaccardIdenticalWithDupes(t *testing.T) {
	// 大量重复 n-gram：修复前会把 inter 按多重集累加导致 Jaccard 失真
	a := make([]uint64, 0, 200)
	for i := 0; i < 100; i++ {
		a = append(a, 1, 2)
	}
	b := append([]uint64(nil), a...)
	j := NGramJaccard(a, b)
	if j < 0.99 {
		t.Fatalf("identical multiset jaccard=%v want ~1", j)
	}
	if !PassPrefilter(a, b, 0.3) {
		t.Fatal("prefilter should pass identical sequences")
	}
}

func TestNGramJaccardDisjoint(t *testing.T) {
	a := []uint64{1, 2, 3}
	b := []uint64{4, 5, 6}
	if NGramJaccard(a, b) != 0 {
		t.Fatalf("disjoint want 0")
	}
}
