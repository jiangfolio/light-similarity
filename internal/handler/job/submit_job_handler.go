package job

import (
	"net/http"

	"github.com/jiangbyte/light-similarity/common/response"
	logicjob "github.com/jiangbyte/light-similarity/internal/logic/job"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func SubmitJobHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.JobSubmitReq
		if err := response.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := logicjob.NewSubmitJobLogic(r.Context(), svcCtx)
		resp, err := l.SubmitJob(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
