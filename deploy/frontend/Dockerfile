# ============================================================
# 麟烬论坛 - 前端镜像
# 构建：Node 构建静态产物 → Nginx 托管静态资源并反向代理 API
# ============================================================

# ---- 构建阶段 ----
FROM node:24-alpine AS builder

WORKDIR /build

COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

# ---- 运行阶段 ----
FROM nginx:1.27-alpine

COPY --from=builder /build/dist /usr/share/nginx/html
COPY deploy/nginx/nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
