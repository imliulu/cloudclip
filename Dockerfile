# 多阶段构建 - 前端构建阶段
FROM node:20-alpine AS frontend-builder

WORKDIR /app/frontend

# 复制前端依赖文件
COPY cloudclip-web/package*.json ./

# 安装前端依赖（包括开发依赖，因为构建需要）
RUN npm ci

# 复制前端源代码
COPY cloudclip-web/ ./

# 构建前端
RUN npm run build

# 后端构建阶段
FROM golang:1.21-alpine AS backend-builder

WORKDIR /app

# 安装必要的构建工具
RUN apk add --no-cache gcc musl-dev

# 复制 Go 依赖文件
COPY go.mod go.sum ./

# 下载 Go 依赖
RUN go mod download

# 复制后端源代码
COPY . .

# 构建后端应用
RUN CGO_ENABLED=1 GOOS=linux go build -a -ldflags '-linkmode external -extldflags "-static"' -o main main.go

# Nginx 前端服务
FROM nginx:alpine AS frontend

# 从前端构建阶段复制静态文件
COPY --from=frontend-builder /app/frontend/dist /usr/share/nginx/html

# 复制 Nginx 配置
COPY nginx.conf /etc/nginx/conf.d/default.conf

# 暴露端口
EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]

# 后端服务
FROM alpine:latest AS backend

WORKDIR /app

# 安装运行时依赖
RUN apk --no-cache add ca-certificates tzdata

# 设置时区
ENV TZ=Asia/Shanghai

# 创建数据目录
RUN mkdir -p /app/data /app/data/files

# 从后端构建阶段复制可执行文件
COPY --from=backend-builder /app/main .

# 复制配置文件
COPY manifest/config/config.yaml ./manifest/config/
COPY data/init.sql ./data/

# 暴露端口
EXPOSE 8001

# 运行应用
CMD ["./main"]
