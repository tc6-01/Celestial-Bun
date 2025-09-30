# 多阶段构建的 Dockerfile
FROM golang:1.21-alpine AS builder

# 设置工作目录
WORKDIR /app

# 安装必要的工具
RUN apk add --no-cache git

# 复制 go mod 文件
COPY go.mod go.sum ./

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建应用 (Ego版本)
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o celestial-bun-ego cmd/ego-server/*.go

# 构建CLI版本
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o celestial-bun-cli cmd/celestial-bun/*.go

# 运行阶段
FROM alpine:latest

# 安装运行时依赖
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
RUN ln -sf /usr/share/zoneinfo/Asia/Shanghai /etc/localtime

# 创建非root用户
RUN addgroup -g 1001 appgroup && \
    adduser -D -s /bin/sh -u 1001 -G appgroup appuser

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/celestial-bun-ego .
COPY --from=builder /app/celestial-bun-cli .

# 复制配置文件
COPY --from=builder /app/config ./config

# 创建数据目录
RUN mkdir -p /app/data && chown -R appuser:appgroup /app

# 切换到非root用户
USER appuser

# 设置环境变量
ENV EGO_CONFIG_PATH=/app/config/config.toml
ENV GIN_MODE=release

# 暴露端口
EXPOSE 8080

# 健康检查
HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --retries=3 \
  CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

# 默认运行Ego版本
CMD ["./celestial-bun-ego"]