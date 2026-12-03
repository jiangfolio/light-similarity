package job

import (
	"context"

	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/jobstore"
)

type GetJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetJobLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetJobLogic {
	return &GetJobLogic{ctx: ctx, svcCtx: svcCtx}
}

// GetJob 查询异步任务（完成态仅摘要 + pairs_file）。
func (l *GetJobLogic) GetJob(req *types.JobGetReq) (*types.JobGetResp, error) {
	if req == nil || req.Id == "" {
		return nil, errorx.New(400, "缺少任务 id")
	}
	j, ok := l.svcCtx.Jobs.Get(req.Id)
	if !ok {
		return nil, errorx.New(404, "任务不存在")
	}
	resp := &types.JobGetResp{
		Id:              j.ID,
		Status:          j.Status,
		Phase:           j.Phase,
		SubmissionTotal: j.SubmissionTotal,
		SubmissionDone:  j.SubmissionDone,
		PairTotal:       j.PairTotal,
		PairDone:        j.PairDone,
		Error:           j.Error,
		CreatedAt:       j.CreatedAt.Unix(),
		UpdatedAt:       j.UpdatedAt.Unix(),
	}
	if j.Status == jobstore.StatusDone {
		resp.PairCount = j.Summary.PairCount
		resp.ParseErrorCount = j.Summary.ParseErrorCount
		resp.MaxSimilarity = j.Summary.MaxSimilarity
		resp.OutputDir = j.Summary.OutputDir
		resp.PairsFile = j.Summary.PairsFile
		resp.ManifestFile = j.Summary.ManifestFile
		resp.ParseErrorsFile = j.Summary.ParseErrorsFile
	}
	return resp, nil
}
