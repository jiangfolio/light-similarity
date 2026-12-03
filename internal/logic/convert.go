package logic

import (
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/resultfile"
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

// SummaryToCompareResp 落盘摘要 → 同步 Compare 响应。
func SummaryToCompareResp(sum resultfile.Summary) *types.CompareResp {
	return &types.CompareResp{
		RunId:           sum.RunID,
		Status:          "done",
		PairCount:       sum.PairCount,
		ParseErrorCount: sum.ParseErrorCount,
		MaxSimilarity:   sum.MaxSimilarity,
		OutputDir:       sum.OutputDir,
		PairsFile:       sum.PairsFile,
		ManifestFile:    sum.ManifestFile,
		ParseErrorsFile: sum.ParseErrorsFile,
	}
}
