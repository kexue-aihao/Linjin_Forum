# ============================================================
# 麟烬论坛 - All-in-one 镜像（单容器：Go 后端 + 前端静态资源）
# 适用于 1Panel / 反向代理场景：容器只暴露一个 HTTP 端口，
# 数据库使用外部 PostgreSQL（如 1Panel 应用商店安装的 PG 容器）。
#
# 手动构建（仓库根目录）：
#   docker build -f deploy/allinone/Dockerfile -t linjin-forum:latest .
# ============================================================

# 国内本机构建可传：--build-arg NPM_REGISTRY=https://registry.npmmirror.com \
#                    --build-arg GOPROXY=https://goproxy.cn,direct

# ---- 前端构建 ----
FROM node:24-alpine AS frontend
ARG NPM_REGISTRY=https://registry.npmjs.org
WORKDIR /build
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --registry=$NPM_REGISTRY
COPY frontend/ ./
RUN npm run build

# ---- 后端构建 ----
FROM golang:1.26-alpine AS backend
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=$GOPROXY \
    CGO_ENABLED=0 \
    GOOS=linux
WORKDIR /build
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN go build -ldflags="-s -w" -o /out/forum-server ./cmd/server

# ---- 运行时 ----
FROM alpine:3.20
RUN adduser -D -u 10001 forum && apk add --no-cache wget tzdata
WORKDIR /app

COPY --from=backend /out/forum-server /app/forum-server
COPY --from=frontend /build/dist /app/dist

ENV FORUM_PORT=8080 \
    FORUM_FRONTEND_DIST=/app/dist \
    FORUM_DB_DRIVER=pg \
    GIN_MODE=release

USER forum
EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://localhost:8080/api/health || exit 1

ENTRYPOINT ["/app/forum-server"]
