package logic

import (
	"github.com/jiangbyte/light-similarity/pb"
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

// FromPBCompareParams 提取逐任务比对参数（不涉及输入解析）。
func FromPBCompareParams(in *pb.CompareRequest) CompareParams {
	var p CompareParams
	if in == nil {
		return p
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
	return p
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
