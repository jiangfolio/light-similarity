package job

import (
	"net/http"

	"github.com/jiangbyte/light-similarity/common/errorx"
	logicjob "github.com/jiangbyte/light-similarity/internal/logic/job"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// UploadJobHandler POST /api/v1/jobs/upload — multipart 压缩包上传。
func UploadJobHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		maxBytes := svcCtx.Config.MaxBytes
		if maxBytes <= 0 {
			maxBytes = 32 << 20
		}
		if err := r.ParseMultipartForm(maxBytes); err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(400, "multipart 解析失败"))
			return
		}
		params, err := logicjob.ParseUploadForm(r.MultipartForm)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := logicjob.NewUploadJobLogic(r.Context(), svcCtx)
		resp, err := l.UploadJob(params)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
