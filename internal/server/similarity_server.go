package server

import (
	"context"
	"io"

	logiccompare "github.com/jiangbyte/light-similarity/internal/logic/compare"
	"github.com/jiangbyte/light-similarity/internal/logic/health"
	logicjob "github.com/jiangbyte/light-similarity/internal/logic/job"
	logicresult "github.com/jiangbyte/light-similarity/internal/logic/result"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pb"
)

// SimilarityServer gRPC 实现，复用 HTTP 同一套 Logic/Engine。
type SimilarityServer struct {
	pb.UnimplementedSimilarityServer
	svcCtx *svc.ServiceContext
}

func NewSimilarityServer(ctx *svc.ServiceContext) *SimilarityServer {
	return &SimilarityServer{svcCtx: ctx}
}

func (s *SimilarityServer) Health(ctx context.Context, _ *pb.HealthRequest) (*pb.HealthReply, error) {
	resp, err := health.NewHealthLogic(ctx, s.svcCtx).Health()
	if err != nil {
		return nil, err
	}
	return &pb.HealthReply{Status: resp.Status, Languages: resp.Languages}, nil
}

func (s *SimilarityServer) Compare(ctx context.Context, in *pb.CompareRequest) (*pb.CompareReply, error) {
	req := &types.CompareReq{
		CompareParams: pbToCompareParams(
			in.Language, in.MinMatch, in.Threshold, in.TopK,
			in.Workers, in.TokenizeWorkers, in.NgramSize,
			in.MaxCandidatePairs, in.MaxMatches,
			in.EnableLsh, in.OmitMatches,
		),
		Submissions: pbSubsToTypes(in.Submissions),
	}
	resp, err := logiccompare.NewCompareLogic(ctx, s.svcCtx).Compare(req)
	if err != nil {
		return nil, err
	}
	return typesToCompareReply(resp), nil
}

func (s *SimilarityServer) Submit(ctx context.Context, in *pb.SubmitRequest) (*pb.SubmitReply, error) {
	req := &types.JobSubmitReq{
		CompareParams: pbToCompareParams(
			in.Language, in.MinMatch, in.Threshold, in.TopK,
			in.Workers, in.TokenizeWorkers, in.NgramSize,
			in.MaxCandidatePairs, in.MaxMatches,
			in.EnableLsh, in.OmitMatches,
		),
		SourceDir:   in.SourceDir,
		Submissions: pbSubsToTypes(in.Submissions),
	}
	resp, err := logicjob.NewSubmitJobLogic(ctx, s.svcCtx).SubmitJob(req)
	if err != nil {
		return nil, err
	}
	return &pb.SubmitReply{Id: resp.Id, Status: resp.Status}, nil
}

func (s *SimilarityServer) GetJob(ctx context.Context, in *pb.GetJobRequest) (*pb.GetJobReply, error) {
	resp, err := logicjob.NewGetJobLogic(ctx, s.svcCtx).GetJob(&types.JobGetReq{Id: in.Id})
	if err != nil {
		return nil, err
	}
	return &pb.GetJobReply{
		Id: resp.Id, Status: resp.Status, Error: resp.Error,
		CreatedAt: resp.CreatedAt, UpdatedAt: resp.UpdatedAt,
		Phase:             resp.Phase,
		SubmissionTotal:   int32(resp.SubmissionTotal),
		SubmissionDone:    int32(resp.SubmissionDone),
		PairTotal:         int32(resp.PairTotal),
		PairDone:          int32(resp.PairDone),
		PairCount:         int32(resp.PairCount),
		ParseErrorCount:   int32(resp.ParseErrorCount),
		MaxSimilarity:     resp.MaxSimilarity,
		OutputDir:         resp.OutputDir,
		PairsFile:         resp.PairsFile,
		ManifestFile:      resp.ManifestFile,
		ParseErrorsFile:   resp.ParseErrorsFile,
	}, nil
}

func (s *SimilarityServer) GetResult(req *pb.GetResultRequest, stream pb.Similarity_GetResultServer) error {
	l := logicresult.NewGetResultLogic(stream.Context(), s.svcCtx)
	f, _, err := l.Open(&types.ResultGetReq{RunId: req.GetRunId(), File: req.GetFile()})
	if err != nil {
		return err
	}
	defer f.Close()
	buf := make([]byte, 32*1024)
	for {
		n, rerr := f.Read(buf)
		if n > 0 {
			if err := stream.Send(&pb.ResultChunk{Data: append([]byte(nil), buf[:n]...)}); err != nil {
				return err
			}
		}
		if rerr == io.EOF {
			return nil
		}
		if rerr != nil {
			return rerr
		}
	}
}

func pbToCompareParams(
	lang string, minMatch int32, threshold float64, topK int32,
	workers, tokWorkers, ngram, maxCand, maxMatches int32,
	enableLSH, omitMatches *bool,
) types.CompareParams {
	return types.CompareParams{
		Language:          lang,
		MinMatch:          int(minMatch),
		Threshold:         threshold,
		TopK:              int(topK),
		Workers:           int(workers),
		TokenizeWorkers:   int(tokWorkers),
		NGramSize:         int(ngram),
		MaxCandidatePairs: int(maxCand),
		MaxMatches:        int(maxMatches),
		EnableLSH:         enableLSH,
		OmitMatches:       omitMatches,
	}
}

func pbSubsToTypes(subs []*pb.Submission) []types.SubmissionIn {
	out := make([]types.SubmissionIn, 0, len(subs))
	for _, s := range subs {
		files := make([]types.FileContent, 0, len(s.Files))
		for _, f := range s.Files {
			files = append(files, types.FileContent{Path: f.Path, Content: f.Content})
		}
		out = append(out, types.SubmissionIn{Id: s.Id, Files: files})
	}
	return out
}

func typesToCompareReply(resp *types.CompareResp) *pb.CompareReply {
	if resp == nil {
		return &pb.CompareReply{}
	}
	return &pb.CompareReply{
		RunId:           resp.RunId,
		Status:          resp.Status,
		PairCount:       int32(resp.PairCount),
		ParseErrorCount: int32(resp.ParseErrorCount),
		MaxSimilarity:   resp.MaxSimilarity,
		OutputDir:       resp.OutputDir,
		PairsFile:       resp.PairsFile,
		ManifestFile:    resp.ManifestFile,
		ParseErrorsFile: resp.ParseErrorsFile,
	}
}
