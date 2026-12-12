# 多阶段构建 light-similarity（NATS worker + health）；默认国内 Go 代理
FROM golang:latest AS build
ARG GOPROXY=https://goproxy.cn,direct
WORKDIR /src
ENV GOPROXY=${GOPROXY}
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/light-similarity .

FROM debian:bookworm-slim
ENV DEBIAN_FRONTEND=noninteractive
# 优先阿里云 Debian 源；仅需 CA（etcd / 外部 HTTPS）
RUN set -eux; \
    if [ -f /etc/apt/sources.list.d/debian.sources ]; then \
      sed -i 's|deb.debian.org|mirrors.aliyun.com|g; s|security.debian.org|mirrors.aliyun.com|g' /etc/apt/sources.list.d/debian.sources; \
    fi; \
    if [ -f /etc/apt/sources.list ]; then \
      sed -i 's|deb.debian.org|mirrors.aliyun.com|g; s|security.debian.org|mirrors.aliyun.com|g' /etc/apt/sources.list; \
    fi; \
    apt-get update; \
    apt-get install -y --no-install-recommends ca-certificates; \
    rm -rf /var/lib/apt/lists/*

COPY --from=build /out/light-similarity /usr/local/bin/light-similarity
COPY etc/similarity.yaml /etc/light-similarity/similarity.yaml
RUN mkdir -p /var/tmp/light-similarity/outputs

WORKDIR /var/tmp/light-similarity
EXPOSE 8890 8891
CMD ["light-similarity", "-f", "/etc/light-similarity/similarity.yaml"]
