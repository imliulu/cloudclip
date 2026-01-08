# CloudClip - 云剪贴板

基于 GoFrame 和 Vue 3 的云剪贴板应用，支持房间管理和文件共享。

## 技术栈

### 后端
- GoFrame v2.7.1 - Web 框架
- SQLite - 数据库
- Snowflake - 分布式 ID 生成
- JWT - 身份认证

### 前端
- Vue 3 - 前端框架
- Element Plus - UI 组件库
- TypeScript - 类型支持
- Vite - 构建工具

## 快速开始

### 后端启动

```bash
# 安装依赖
go mod tidy

# 启动服务
go run main.go
```

后端将运行在 `http://localhost:8000`

### 前端启动

```bash
# 进入前端目录
cd cloudclip-web

# 安装依赖（首次运行）
npm install

# 启动开发服务器
npm run dev
```

前端将运行在 `http://localhost:5173`

## 功能特性

- ✅ 房间管理：创建、查看、删除房间
- ✅ 文件上传下载：支持房间内文件共享
- ✅ SQLite 数据库：轻量级，无需额外配置
- ✅ RESTful API
- ✅ 现代化 UI 界面

## 数据库

项目使用 SQLite 作为数据库，首次运行时会自动创建 `data/cloudclip.db` 文件。

### 数据库表结构

- `users` - 用户表
- `rooms` - 房间表

## API 接口

### 房间相关
- `POST /room/` - 创建房间
- `GET /room/` - 获取房间列表
- `GET /room/{id}` - 获取房间信息
- `PUT /room/{id}` - 更新房间
- `DELETE /room/{roomId}` - 删除房间
- `POST /room/{id}/join/` - 加入房间

### 文件相关
- `POST /room/{id}/file` - 上传文件
- `GET /room/{id}/file/{name}` - 下载文件

## 项目结构

```
.
├── api/                  # API 定义
├── internal/            # 内部代码
│   ├── cmd/            # 命令行
│   ├── controller/     # 控制器
│   ├── dao/            # 数据访问
│   ├── logic/          # 业务逻辑
│   ├── model/          # 数据模型
│   └── middleware/     # 中间件
├── cloudclip-web/       # 前端项目
├── data/                # SQLite 数据库
└── manifest/            # 配置文件
```

## 开发说明

- 数据库配置文件：`manifest/config/config.yaml`
- 前端 API 配置：`cloudclip-web/src/api/room.ts`
- 环境变量配置：`cloudclip-web/.env.development`

## Docker 部署

### 快速开始

使用提供的脚本一键构建和部署：

```bash
./docker-build.sh
```

### 手动部署

#### 1. 构建镜像

```bash
docker build -t cloudclip:latest .
```

#### 2. 使用 docker-compose 启动

```bash
docker-compose up -d
```

#### 3. 或者直接使用 docker run

```bash
docker run -d \
  --name cloudclip \
  -p 8000:8000 \
  -v $(pwd)/data:/app/data \
  -e TZ=Asia/Shanghai \
  cloudclip:latest
```

### 访问应用

应用启动后，访问 http://localhost:8000

### 查看日志

```bash
# 使用 docker-compose
docker-compose logs -f

# 或使用 docker
docker logs -f cloudclip
```

### 停止服务

```bash
# 使用 docker-compose
docker-compose down

# 或使用 docker
docker stop cloudclip
docker rm cloudclip
```

### 数据持久化

数据存储在 `./data` 目录：
- `data/cloudclip.db` - SQLite 数据库文件
- `data/files/` - 上传的文件

确保该目录有正确的读写权限。

## License

MIT