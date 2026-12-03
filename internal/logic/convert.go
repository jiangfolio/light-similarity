package logic

import (
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/compare"
)

// ToSubmissionInputs 将 API 提交转为引擎输入。
func ToSubmissionInputs(subs []types.SubmissionIn) []compare.SubmissionInput {
	out := make([]compare.SubmissionInput, 0, len(subs))
	for _, s := range subs {
		files := make([]compare.FileInput, 0, len(s.Files))
		for _, f := range s.Files {
			files = append(files, compare.FileInput{Path: f.Path, Content: []byte(f.Content)})
		}
		out = append(out, compare.SubmissionInput{ID: s.Id, Files: files})
	}
	return out
}

// ToCompareResp 引擎结果 → API 响应。
func ToCompareResp(r compare.EngineResult) *types.CompareResp {
	pairs := make([]types.PairOut, 0, len(r.Pairs))
	for _, p := range r.Pairs {
		pairs = append(pairs, types.PairOut{
			A: p.A, B: p.B, Similarity: p.Similarity,
			Matches: toMatches(p.Matches),
		})
	}
	perrs := make([]types.ParseErrorOut, 0, len(r.ParseErrors))
	for _, e := range r.ParseErrors {
		perrs = append(perrs, types.ParseErrorOut{
			Submission: e.Submission, File: e.File, Error: e.Error,
		})
	}
	return &types.CompareResp{Pairs: pairs, ParseErrors: perrs}
}

func toMatches(ms []compare.Match) []types.MatchSpan {
	if len(ms) == 0 {
		return nil
	}
	out := make([]types.MatchSpan, len(ms))
	for i, m := range ms {
		out[i] = types.MatchSpan{
			AStart: m.AStart, AEnd: m.AEnd,
			BStart: m.BStart, BEnd: m.BEnd,
			Length: m.Length,
		}
	}
	return out
}
