# ============================================================
# 麟烬论坛 - 后端镜像（多阶段构建）
# 构建：Go 静态编译 → Alpine 精简运行时（非 root）
# ============================================================

# ---- 构建阶段 ----
FROM golang:1.26-alpine AS builder

ENV GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0 \
    GOOS=linux

WORKDIR /build

# 先拷贝依赖清单以利用 Docker 层缓存
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# 拷贝源码并编译
COPY backend/ ./
RUN go build -ldflags="-s -w" -o /out/forum-server ./cmd/server

# ---- 运行阶段 ----
FROM alpine:3.20

# 非 root 运行
RUN adduser -D -u 10001 forum
WORKDIR /app

COPY --from=builder /out/forum-server /app/forum-server

# 健康检查依赖 wget（busybox 自带）
RUN apk add --no-cache wget

USER forum
EXPOSE 8080

ENTRYPOINT ["/app/forum-server"]
