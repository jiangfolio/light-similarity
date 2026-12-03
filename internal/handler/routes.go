package handler

import (
	"net/http"

	"github.com/jiangbyte/light-similarity/internal/handler/compare"
	"github.com/jiangbyte/light-similarity/internal/handler/health"
	"github.com/jiangbyte/light-similarity/internal/handler/job"
	"github.com/jiangbyte/light-similarity/internal/handler/result"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterHandlers 注册 HTTP 路由。
func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		[]rest.Route{
			{Method: http.MethodGet, Path: "/api/v1/health", Handler: health.HealthHandler(serverCtx)},
		},
	)
	server.AddRoutes(
		rest.WithMiddleware(serverCtx.AuthMiddleware,
			rest.Route{Method: http.MethodPost, Path: "/api/v1/compare", Handler: compare.CompareHandler(serverCtx)},
			rest.Route{Method: http.MethodPost, Path: "/api/v1/jobs", Handler: job.SubmitJobHandler(serverCtx)},
			rest.Route{Method: http.MethodPost, Path: "/api/v1/jobs/upload", Handler: job.UploadJobHandler(serverCtx)},
			rest.Route{Method: http.MethodGet, Path: "/api/v1/jobs/:id", Handler: job.GetJobHandler(serverCtx)},
			rest.Route{Method: http.MethodGet, Path: "/api/v1/results/:run_id", Handler: result.GetResultHandler(serverCtx)},
		),
	)
}
