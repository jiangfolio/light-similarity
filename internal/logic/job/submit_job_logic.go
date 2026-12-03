package job

import (
	"context"
	"errors"
	"strings"

	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/internal/logic"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/compare"
	"github.com/jiangbyte/light-similarity/pkg/ingest"
	"github.com/jiangbyte/light-similarity/pkg/jobstore"
)

type SubmitJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSubmitJobLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SubmitJobLogic {
	return &SubmitJobLogic{ctx: ctx, svcCtx: svcCtx}
}

// SubmitJob 异步批量任务：JSON 提交或 source_dir（需配置 SubmissionRoot）。
func (l *SubmitJobLogic) SubmitJob(req *types.JobSubmitReq) (*types.JobSubmitResp, error) {
	if req == nil {
		return nil, errorx.New(400, "请求为空")
	}

	// 1. 解析提交来源：source_dir 或 inline submissions
	inputs, err := l.resolveInputs(req)
	if err != nil {
		return nil, err
	}
	if len(inputs) < 2 {
		return nil, errorx.New(400, "至少需要两份提交")
	}

	// 2. 提交异步任务；超限返回 429
	opt := l.svcCtx.BuildEngineOpt(true, req.CompareParams)
	j, err := l.svcCtx.Jobs.Submit(l.ctx, inputs, opt)
	if err != nil {
		if errors.Is(err, jobstore.ErrTooManyJobs) {
			return nil, errorx.New(429, "任务过多，请稍后重试")
		}
		return nil, err
	}
	return &types.JobSubmitResp{Id: j.ID, Status: j.Status}, nil
}

func (l *SubmitJobLogic) resolveInputs(req *types.JobSubmitReq) ([]compare.SubmissionInput, error) {
	sourceDir := strings.TrimSpace(req.SourceDir)
	if sourceDir != "" {
		root := strings.TrimSpace(l.svcCtx.Config.Compare.SubmissionRoot)
		if root == "" {
			return nil, errorx.New(400, "未配置 Compare.SubmissionRoot，无法使用 source_dir")
		}
		abs, err := ingest.ResolveUnderRoot(root, sourceDir)
		if err != nil {
			return nil, errorx.New(400, "非法 source_dir")
		}
		inputs, err := ingest.LoadDir(abs, l.svcCtx.IngestOpt(req.Language))
		if err != nil {
			return nil, errorx.New(400, err.Error())
		}
		return inputs, nil
	}
	if len(req.Submissions) < 2 {
		return nil, errorx.New(400, "至少需要两份提交，或提供 source_dir")
	}
	return logic.ToSubmissionInputs(req.Submissions), nil
}
