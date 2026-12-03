package compare

import (
	"net/http"

	"github.com/jiangbyte/light-similarity/common/response"
	logiccompare "github.com/jiangbyte/light-similarity/internal/logic/compare"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CompareHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CompareReq
		if err := response.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := logiccompare.NewCompareLogic(r.Context(), svcCtx)
		resp, err := l.Compare(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
