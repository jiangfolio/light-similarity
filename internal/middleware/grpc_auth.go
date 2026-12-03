package middleware

import (
	"context"
	"strings"
	"time"

	"github.com/jiangbyte/light-similarity/pkg/auth"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// UnarySignAuth gRPC 一元鉴权拦截器。
func UnarySignAuth(enabled bool, verifier *auth.Verifier) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		if !enabled {
			return handler(ctx, req)
		}
		md, _ := metadata.FromIncomingContext(ctx)
		if v := firstMD(md, "authorization"); strings.HasPrefix(strings.ToLower(v), "bearer ") {
			return nil, status.Error(codes.Unauthenticated, auth.ReasonMessage("bearer_forbidden"))
		}
		cred := auth.Credentials{
			AccessKey: firstMD(md, "x-access-key"),
			Timestamp: firstMD(md, "x-timestamp"),
			Nonce:     firstMD(md, "x-nonce"),
			Sign:      firstMD(md, "x-sign"),
		}
		// gRPC 体签名：对空 body 哈希（元数据鉴权模式）；与 HTTP 一致可用 metadata-only
		res := verifier.Check(cred, nil, false, time.Now())
		if !res.OK {
			return nil, status.Error(codes.Unauthenticated, auth.ReasonMessage(res.Reason))
		}
		return handler(ctx, req)
	}
}

func firstMD(md metadata.MD, key string) string {
	vs := md.Get(key)
	if len(vs) == 0 {
		return ""
	}
	return strings.TrimSpace(vs[0])
}
