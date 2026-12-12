package handler

import (
	"net/http"

	"github.com/jiangbyte/light-similarity/internal/handler/health"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/zeromicro/go-zero/rest"
)

// RegisterHandlers 注册 HTTP 路由（仅 health）。
func RegisterHandlers(server *rest.Server, serverCtx *svc.ServiceContext) {
	server.AddRoutes(
		[]rest.Route{
			{Method: http.MethodGet, Path: "/api/v1/health", Handler: health.HealthHandler(serverCtx)},
		},
	)
}
