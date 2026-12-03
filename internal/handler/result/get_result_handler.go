package result

import (
	"net/http"

	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/common/response"
	logicresult "github.com/jiangbyte/light-similarity/internal/logic/result"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// GetResultHandler GET /api/v1/results/:run_id?file=pairs|manifest|parse_errors
func GetResultHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ResultGetReq
		if err := response.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := logicresult.NewGetResultLogic(r.Context(), svcCtx)
		f, name, err := l.Open(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if err := logicresult.WriteTo(w, f, name); err != nil {
			httpx.ErrorCtx(r.Context(), w, errorx.New(500, "写出结果失败"))
		}
	}
}
