package job

import (
	"context"

	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/internal/logic"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
)

type SubmitJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmitJobLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmitJobLogic {
	return &SubmitJobLogic{ctx: ctx, svcCtx: svcCtx}
}

// SubmitJob 异步批量任务。
func (l *SubmitJobLogic) SubmitJob(req *types.JobSubmitReq) (*types.JobSubmitResp, error) {
	if req == nil || len(req.Submissions) < 2 {
		return nil, errorx.New(400, "至少需要两份提交")
	}
	opt := l.svcCtx.EngineOpt(req.Language, req.MinMatch, req.Threshold, req.TopK)
	j := l.svcCtx.Jobs.Submit(l.ctx, logic.ToSubmissionInputs(req.Submissions), opt)
	return &types.JobSubmitResp{Id: j.ID, Status: j.Status}, nil
}
