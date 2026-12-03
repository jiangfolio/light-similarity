package result

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/jiangbyte/light-similarity/common/errorx"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/internal/types"
)

type GetResultLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetResultLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetResultLogic {
	return &GetResultLogic{ctx: ctx, svcCtx: svcCtx}
}

// Open 打开落盘文件供 handler 流式写出。
func (l *GetResultLogic) Open(req *types.ResultGetReq) (*os.File, string, error) {
	if req == nil || strings.TrimSpace(req.RunId) == "" {
		return nil, "", errorx.New(400, "缺少 run_id")
	}
	which := strings.TrimSpace(req.File)
	if which == "" {
		which = "pairs"
	}
	f, name, err := l.svcCtx.Results.Store.Open(req.RunId, which)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", errorx.New(404, "结果文件不存在")
		}
		return nil, "", errorx.New(400, "非法路径或文件类型")
	}
	l.svcCtx.Results.Touch(req.RunId)
	return f, name, nil
}

// WriteTo 将结果文件写入 HTTP 响应。
func WriteTo(w http.ResponseWriter, f *os.File, name string) error {
	defer f.Close()
	switch name {
	case "manifest.json":
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "application/x-ndjson; charset=utf-8")
	}
	w.Header().Set("Content-Disposition", "attachment; filename=\""+name+"\"")
	_, err := io.Copy(w, f)
	return err
}
