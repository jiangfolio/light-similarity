package server

import (
	"context"

	logiccompare "github.com/jiangbyte/light-similarity/internal/logic/compare"
	"github.com/jiangbyte/light-similarity/internal/logic/health"
	logicjob "github.com/jiangbyte/light-similarity/internal/logic/job"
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
		Language:    in.Language,
		MinMatch:    int(in.MinMatch),
		Threshold:   in.Threshold,
		TopK:        int(in.TopK),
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
		Language:    in.Language,
		MinMatch:    int(in.MinMatch),
		Threshold:   in.Threshold,
		TopK:        int(in.TopK),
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
	out := &pb.GetJobReply{
		Id: resp.Id, Status: resp.Status, Error: resp.Error,
		CreatedAt: resp.CreatedAt, UpdatedAt: resp.UpdatedAt,
	}
	cr := typesToCompareReply(&types.CompareResp{Pairs: resp.Pairs, ParseErrors: resp.ParseErrors})
	out.Pairs = cr.Pairs
	out.ParseErrors = cr.ParseErrors
	return out, nil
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
	pairs := make([]*pb.PairResult, 0, len(resp.Pairs))
	for _, p := range resp.Pairs {
		ms := make([]*pb.MatchSpan, 0, len(p.Matches))
		for _, m := range p.Matches {
			ms = append(ms, &pb.MatchSpan{
				AStart: int32(m.AStart), AEnd: int32(m.AEnd),
				BStart: int32(m.BStart), BEnd: int32(m.BEnd),
				Length: int32(m.Length),
			})
		}
		pairs = append(pairs, &pb.PairResult{
			A: p.A, B: p.B, Similarity: p.Similarity, Matches: ms,
		})
	}
	perrs := make([]*pb.ParseError, 0, len(resp.ParseErrors))
	for _, e := range resp.ParseErrors {
		perrs = append(perrs, &pb.ParseError{
			Submission: e.Submission, File: e.File, Error: e.Error,
		})
	}
	return &pb.CompareReply{Pairs: pairs, ParseErrors: perrs}
}
