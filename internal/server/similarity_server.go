package server

import (
	"context"

	"github.com/jiangbyte/light-similarity/internal/logic/health"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/pb"
)

// SimilarityServer gRPC 实现，仅保留 Health（执行入口见 NATS，docs/protocol.md）。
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
