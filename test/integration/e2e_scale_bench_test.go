package integration_test

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/lang"
)

// genJavaClustered 同簇仅改标识符（Type-2）；跨簇改控制骨架。
func genJavaClustered(cluster, member, methods int) []byte {
	s := fmt.Sprintf("public class C%dM%d {\n", cluster, member)
	for m := 0; m < methods; m++ {
		fn := fmt.Sprintf("f%d_%d", m, member)
		acc := fmt.Sprintf("a%d", member)
		idx := fmt.Sprintf("i%d", member)
		init := cluster % 5
		mul := 2 + cluster%3
		s += fmt.Sprintf("  public static int %s(int n) {\n", fn)
		s += fmt.Sprintf("    int %s = %d;\n", acc, init)
		s += fmt.Sprintf("    for (int %s = 1; %s <= n; %s++) {\n", idx, idx, idx)
		s += fmt.Sprintf("      if (%s %% 2 == 0) { %s = %s + %s; } else { %s = %s + %s * %d; }\n",
			idx, acc, acc, idx, acc, acc, idx, mul)
		if cluster%2 == 0 {
			s += fmt.Sprintf("      if (%s > %d) { %s = %s - %d; }\n", acc, 900+cluster, acc, acc, 3+cluster%4)
		} else {
			s += fmt.Sprintf("      while (%s < 0) { %s = %s + 1; break; }\n", acc, acc, acc)
		}
		s += fmt.Sprintf("    }\n    return %s;\n  }\n", acc)
	}
	return []byte(s + "}\n")
}

func buildClusteredInputs(n, clusters, methods int) []compare.SubmissionInput {
	out := make([]compare.SubmissionInput, n)
	for i := 0; i < n; i++ {
		cl := i % clusters
		mem := i / clusters
		id := fmt.Sprintf("c%02dm%04d", cl, mem)
		out[i] = compare.SubmissionInput{
			ID: id,
			Files: []compare.FileInput{{
				Path:    id + ".java",
				Content: genJavaClustered(cl, mem, methods),
			}},
		}
	}
	return out
}

type scaleRow struct {
	N, Clusters, Methods, Workers, MaxCand int
	BytesAvg                               int
	Elapsed                                time.Duration
	Pairs, PairJobs, ParseErrors           int
}

func runScaleClustered(n, clusters, methods, workers, maxCand int) scaleRow {
	inputs := buildClusteredInputs(n, clusters, methods)
	total := 0
	for _, in := range inputs {
		total += len(in.Files[0].Content)
	}
	eng := compare.NewEngine(lang.Default())
	var pairJobs atomic.Int32
	opt := compare.EngineOptions{
		Language: "java", MinMatch: 12, Threshold: 0.3, TopK: 200,
		MaxConcurrent: workers, TokenizeWorkers: workers,
		EnableLSH: true, OmitMatches: true, MaxCandidatePairs: maxCand,
		OnProgress: func(p compare.Progress) {
			if p.Phase == compare.PhaseCompare && p.PairTotal > 0 {
				pairJobs.Store(int32(p.PairTotal))
			}
		},
	}
	_ = eng.Run(context.Background(), buildClusteredInputs(8, 4, methods), opt)
	pairJobs.Store(0)

	t0 := time.Now()
	res := eng.Run(context.Background(), inputs, opt)
	return scaleRow{
		N: n, Clusters: clusters, Methods: methods, Workers: workers, MaxCand: maxCand,
		BytesAvg: total / n, Elapsed: time.Since(t0),
		Pairs: len(res.Pairs), PairJobs: int(pairJobs.Load()), ParseErrors: len(res.ParseErrors),
	}
}

// TestE2ELargeScaleSpeed 大规模墙钟（合成多簇 Java；-short 跳过）。
func TestE2ELargeScaleSpeed(t *testing.T) {
	if testing.Short() {
		t.Skip("large scale speed")
	}
	cases := []struct {
		n, clusters, methods, workers, maxCand int
	}{
		// 提交规模爬升（~0.6KB tokens/文件，候选上限 2万）
		{100, 10, 8, 8, 20000},
		{200, 20, 8, 8, 20000},
		{500, 25, 8, 8, 20000},
		{1000, 40, 8, 16, 20000},
		{2000, 50, 8, 16, 20000},
		// 更大单文件（~905 tokens），候选仍封顶 2 万
		{500, 25, 12, 16, 20000},
	}

	hdr := fmt.Sprintf("%6s %8s %8s %8s %8s %10s %12s %8s %10s %10s",
		"N", "clusters", "methods", "workers", "maxCand", "avg_bytes", "wall", "pairs", "gst_jobs", "ms/sub")
	t.Log("==== Large-scale speed (clustered Java Type-2 synthetic) ====")
	t.Log(hdr)
	fmt.Fprintln(os.Stderr, hdr)

	for _, c := range cases {
		row := runScaleClustered(c.n, c.clusters, c.methods, c.workers, c.maxCand)
		if row.ParseErrors > 0 {
			t.Fatalf("N=%d parse_errors=%d", row.N, row.ParseErrors)
		}
		if row.PairJobs == 0 {
			t.Fatalf("N=%d expected GST candidates > 0", row.N)
		}
		if row.Pairs == 0 {
			t.Fatalf("N=%d expected reported pairs > 0", row.N)
		}
		msPer := float64(row.Elapsed.Microseconds()) / 1000.0 / float64(row.N)
		line := fmt.Sprintf("%6d %8d %8d %8d %8d %10d %12s %8d %10d %10.2f",
			row.N, row.Clusters, row.Methods, row.Workers, row.MaxCand, row.BytesAvg,
			row.Elapsed.Round(time.Millisecond), row.Pairs, row.PairJobs, msPer)
		t.Log(line)
		fmt.Fprintln(os.Stderr, line)
	}
}
