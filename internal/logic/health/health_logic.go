package health

import (
	"context"

	"github.com/jiangbyte/light-similarity/internal/svc"
)

// HealthResp 健康检查。
type HealthResp struct {
	Status    string   `json:"status"`
	Languages []string `json:"languages"`
}

type HealthLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHealthLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HealthLogic {
	return &HealthLogic{ctx: ctx, svcCtx: svcCtx}
}

// Health 返回服务状态与已注册语言。
func (l *HealthLogic) Health() (*HealthResp, error) {
	return &HealthResp{
		Status:    "ok",
		Languages: l.svcCtx.Engine.Reg.Languages(),
	}, nil
}
