package compare

import (
	"context"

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

// Compare 同步比对两份及以上提交。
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
	// 2. 跑引擎
	opt := l.svcCtx.EngineOpt(req.Language, req.MinMatch, req.Threshold, req.TopK)
	res := l.svcCtx.Engine.Run(l.ctx, logic.ToSubmissionInputs(req.Submissions), opt)
	return logic.ToCompareResp(res), nil
}
