package logic

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jiangbyte/light-similarity/pb"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/resultfile"
)

// CompareParams 可逐任务覆盖的比对参数（缺省走代码默认）。
type CompareParams struct {
	Language          string
	MinMatch          int
	Threshold         float64
	TopK              int
	Workers           int
	TokenizeWorkers   int
	NGramSize         int
	MaxCandidatePairs int
	MaxMatches        int
	EnableLSH         *bool
	OmitMatches       *bool
}

// FromPBCompareRequest 将 NATS 执行契约转为引擎输入；校验 >=2 份提交、id/files 非空。
func FromPBCompareRequest(in *pb.CompareRequest) (CompareParams, []compare.SubmissionInput, error) {
	p := CompareParams{}
	if in == nil {
		return p, nil, errors.New("请求为空")
	}
	p.Language = in.Language
	p.MinMatch = int(in.MinMatch)
	p.Threshold = in.Threshold
	p.TopK = int(in.TopK)
	p.Workers = int(in.Workers)
	p.TokenizeWorkers = int(in.TokenizeWorkers)
	p.NGramSize = int(in.NgramSize)
	p.MaxCandidatePairs = int(in.MaxCandidatePairs)
	p.MaxMatches = int(in.MaxMatches)
	p.EnableLSH = in.EnableLsh
	p.OmitMatches = in.OmitMatches

	if len(in.Submissions) < 2 {
		return p, nil, errors.New("至少需要两份提交")
	}
	inputs := make([]compare.SubmissionInput, 0, len(in.Submissions))
	for _, s := range in.Submissions {
		if s == nil || strings.TrimSpace(s.Id) == "" {
			return p, nil, errors.New("提交缺少 id")
		}
		if len(s.Files) == 0 {
			return p, nil, fmt.Errorf("提交 %s 缺少文件", s.Id)
		}
		files := make([]compare.FileInput, 0, len(s.Files))
		for _, f := range s.Files {
			if f == nil {
				continue
			}
			files = append(files, compare.FileInput{Path: f.Path, Content: []byte(f.Content)})
		}
		inputs = append(inputs, compare.SubmissionInput{ID: s.Id, Files: files})
	}
	return p, inputs, nil
}

// ToPBCompareResult 将落盘摘要转为 NATS 结果。
func ToPBCompareResult(sum resultfile.Summary) *pb.CompareResult {
	return &pb.CompareResult{
		RunId:           sum.RunID,
		PairCount:       int32(sum.PairCount),
		ParseErrorCount: int32(sum.ParseErrorCount),
		MaxSimilarity:   sum.MaxSimilarity,
		OutputDir:       sum.OutputDir,
		PairsFile:       sum.PairsFile,
		ManifestFile:    sum.ManifestFile,
		ParseErrorsFile: sum.ParseErrorsFile,
	}
}
