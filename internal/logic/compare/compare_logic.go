package compare

import (
	"context"

	"github.com/google/uuid"
	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/internal/logic"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
)

type CompareLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCompareLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CompareLogic {
	return &CompareLogic{ctx: ctx, svcCtx: svcCtx}
}

// Compare 同步比对：跑引擎 → 落盘 → 只返回摘要。
func (l *CompareLogic) Compare(req *types.CompareReq) (*types.CompareResp, error) {
	// 1. 入口校验
	if req == nil || len(req.Submissions) < 2 {
		return nil, errorx.New(400, "至少需要两份提交")
	}
	for _, s := range req.Submissions {
		if s.Id == "" || len(s.Files) == 0 {
			return nil, errorx.New(400, "每份提交需有 id 与 files")
		}
	}
	// 2. 跑引擎（同步默认保留 matches）
	opt := l.svcCtx.BuildEngineOpt(false, req.CompareParams)
	res := l.svcCtx.Engine.Run(l.ctx, logic.ToSubmissionInputs(req.Submissions), opt)
	// 3. 落盘并返回摘要
	runID := uuid.NewString()
	sum, err := l.svcCtx.Results.Persist(runID, res, opt)
	if err != nil {
		return nil, errorx.New(500, "结果落盘失败")
	}
	return logic.SummaryToCompareResp(sum), nil
}
