package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/jiangbyte/light-similarity/common/response"
	"github.com/jiangbyte/light-similarity/internal/config"
	"github.com/jiangbyte/light-similarity/internal/handler"
	"github.com/jiangbyte/light-similarity/internal/middleware"
	"github.com/jiangbyte/light-similarity/internal/server"
	"github.com/jiangbyte/light-similarity/internal/svc"
	"github.com/jiangbyte/light-similarity/pb"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

var configFile = flag.String("f", "etc/similarity.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c, conf.UseEnv())
	if err := c.Validate(); err != nil {
		fmt.Fprintln(os.Stderr, "config:", err)
		os.Exit(1)
	}

	response.Setup()
	ctx := svc.NewServiceContext(c)

	group := service.NewServiceGroup()
	defer group.Stop()

	started := false
	if c.Http.Enabled {
		restServer := rest.MustNewServer(c.RestConf, response.RestOptions()...)
		handler.RegisterHandlers(restServer, ctx)
		group.Add(restServer)
		fmt.Printf("HTTP listening on %s:%d\n", c.Host, c.Port)
		started = true
	}
	if c.Grpc.Enabled {
		rpc := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
			pb.RegisterSimilarityServer(grpcServer, server.NewSimilarityServer(ctx))
			reflection.Register(grpcServer)
		})
		rpc.AddUnaryInterceptors(middleware.UnarySignAuth(c.Auth.Enabled, ctx.Verifier))
		group.Add(rpc)
		fmt.Printf("gRPC listening on %s\n", c.RpcServerConf.ListenOn)
		started = true
	}
	if !started {
		fmt.Fprintln(os.Stderr, "Http 与 Grpc 均为关闭，退出")
		os.Exit(1)
	}

	fmt.Println("light-similarity started")
	group.Start()
}
