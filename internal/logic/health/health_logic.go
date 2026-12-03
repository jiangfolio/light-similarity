package health

import (
	"context"

	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
)

type HealthLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HealthLogic {
	return &HealthLogic{ctx: ctx, svcCtx: svcCtx}
}

// Health 返回服务状态与已注册语言。
func (l *HealthLogic) Health() (*types.HealthResp, error) {
	return &types.HealthResp{
		Status:    "ok",
		Languages: l.svcCtx.Engine.Reg.Languages(),
	}, nil
}
