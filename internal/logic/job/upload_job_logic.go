package job

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"strconv"
	"strings"

	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/jiangbyte/light-similarity/pkg/ingest"
	"github.com/jiangbyte/light-similarity/pkg/jobstore"
)

type UploadJobLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUploadJobLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadJobLogic {
	return &UploadJobLogic{ctx: ctx, svcCtx: svcCtx}
}

// UploadParams multipart 表单解析后的参数。
type UploadParams struct {
	File   multipart.File
	Header *multipart.FileHeader
	types.CompareParams
}

// UploadJob 压缩包上传异步任务。
func (l *UploadJobLogic) UploadJob(p UploadParams) (*types.JobSubmitResp, error) {
	if p.File == nil || p.Header == nil {
		return nil, errorx.New(400, "缺少 file 字段")
	}
	defer p.File.Close()

	// 1. 识别格式并限制读取体积
	format, err := ingest.DetectFormat(p.Header.Filename)
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}
	maxArch := l.svcCtx.Config.Compare.MaxArchiveBytes
	if maxArch <= 0 {
		maxArch = 64 << 20
	}
	lim := int64(maxArch) * 2
	data, err := io.ReadAll(io.LimitReader(p.File, lim+1))
	if err != nil {
		return nil, errorx.New(400, "读取上传文件失败")
	}
	if int64(len(data)) > lim {
		return nil, errorx.New(400, fmt.Sprintf("archive too large: max %d bytes", lim))
	}

	// 2. 解压并按布局分组为提交
	inputs, err := ingest.LoadArchiveBytes(data, format, l.svcCtx.IngestOpt(p.Language))
	if err != nil {
		return nil, errorx.New(400, err.Error())
	}

	// 3. 走统一 JobStore
	opt := l.svcCtx.BuildEngineOpt(true, p.CompareParams)
	j, err := l.svcCtx.Jobs.Submit(l.ctx, inputs, opt)
	if err != nil {
		if errors.Is(err, jobstore.ErrTooManyJobs) {
			return nil, errorx.New(429, "任务过多，请稍后重试")
		}
		return nil, err
	}
	return &types.JobSubmitResp{Id: j.ID, Status: j.Status}, nil
}

// ParseUploadForm 从 multipart form 抽取参数。
func ParseUploadForm(form *multipart.Form) (UploadParams, error) {
	var p UploadParams
	if form == nil {
		return p, errorx.New(400, "需要 multipart/form-data")
	}
	files := form.File["file"]
	if len(files) == 0 {
		return p, errorx.New(400, "缺少 file 字段")
	}
	fh := files[0]
	f, err := fh.Open()
	if err != nil {
		return p, errorx.New(400, "打开上传文件失败")
	}
	p.File = f
	p.Header = fh
	p.Language = firstFormValue(form, "language")
	p.MinMatch = atoiForm(form, "min_match")
	p.TopK = atoiForm(form, "top_k")
	p.Workers = atoiForm(form, "workers")
	p.TokenizeWorkers = atoiForm(form, "tokenize_workers")
	p.NGramSize = atoiForm(form, "ngram_size")
	p.MaxCandidatePairs = atoiForm(form, "max_candidate_pairs")
	p.MaxMatches = atoiForm(form, "max_matches")
	if v := firstFormValue(form, "threshold"); v != "" {
		if f64, err := strconv.ParseFloat(v, 64); err == nil {
			p.Threshold = f64
		}
	}
	p.EnableLSH = parseBoolPtr(firstFormValue(form, "enable_lsh"))
	p.OmitMatches = parseBoolPtr(firstFormValue(form, "omit_matches"))
	return p, nil
}

func firstFormValue(form *multipart.Form, key string) string {
	vs := form.Value[key]
	if len(vs) == 0 {
		return ""
	}
	return strings.TrimSpace(vs[0])
}

func atoiForm(form *multipart.Form, key string) int {
	v := firstFormValue(form, key)
	if v == "" {
		return 0
	}
	n, _ := strconv.Atoi(v)
	return n
}

func parseBoolPtr(v string) *bool {
	if v == "" {
		return nil
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		t := true
		return &t
	case "0", "false", "no", "off":
		f := false
		return &f
	default:
		return nil
	}
}
