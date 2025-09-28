# Star Blog

这是一个使用Go语言重构的博客系统，原本基于Django框架。采用现代化的微服务架构设计，提供高性能的API服务。

## 系统架构

- **API网关/业务服务**: Go (Gin框架)
- **存储**: MySQL（直连，不进容器）
- **缓存/限流/任务队列**: Redis（容器化）
- **异步任务**: Asynq（Redis驱动，独立worker进程）
- **静态文件**: Nginx反代/upload
- **日志与观测**: zap（JSON→stdout）→ Promtail → Loki → Grafana
- **配置**: .env + godotenv
- **鉴权**: JWT（必要时加Casbin做RBAC）
- **迁移**: golang-migrate

## 功能特性

✅ **用户系统**: 注册、登录、JWT认证
✅ **文章管理**: CRUD操作、富文本支持、图片处理
✅ **栏目管理**: 树形结构、层级管理
✅ **评论系统**: 实时评论、分页加载
✅ **用户交互**: 点赞、收藏、打赏
✅ **缓存优化**: Redis缓存热点数据
✅ **限流保护**: IP级别的访问限制
✅ **异步任务**: 图片处理、批量操作
✅ **日志监控**: 结构化日志、请求追踪
✅ **容器化**: Docker + Docker Compose

## 快速开始

### 环境要求
- Go 1.21+
- MySQL 8.0+
- Redis 6.0+
- Docker & Docker Compose (推荐)

### 本地开发

1. **项目初始化**
```bash
git clone <repository>
cd star_blog
make dev-setup
```

2. **配置环境**
```bash
# 编辑 .env 文件，配置数据库连接信息
cp .env.example .env
```

3. **数据库初始化**
```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE star_blog CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 运行迁移
make migrate-up
```

4. **启动开发服务**
```bash
# 启动Redis（如果本地没有）
docker run -d --name redis -p 6379:6379 redis:7-alpine

# 启动API服务
make run

# 另开终端启动Worker
make run-worker
```

### 生产部署

```bash
# 一键部署
make deploy

# 查看服务状态
docker-compose ps

# 查看实时日志
make docker-logs
```

## API接口文档

### 认证相关
```http
POST /api/dweb_login      # 用户登录
POST /api/dweb_register   # 用户注册
POST /api/dweb_autoLogin  # 自动登录验证
POST /api/dweb_logout     # 用户登出
```

### 文章管理
```http
GET  /api/articleData     # 获取文章详情 (需要article_id参数)
POST /api/add_article     # 创建新文章
PUT  /api/add_article     # 更新文章栏目
GET  /api/articleList     # 获取文章列表 (支持分页和栏目筛选)
DELETE /api/deleteArticle # 删除文章
GET  /api/get_article_id  # 获取最新文章ID或热门文章
```

### 栏目系统
```http
GET    /api/dweb_lanmu    # 获取栏目树形结构
PUT    /api/dweb_lanmu    # 保存栏目树
DELETE /api/dweb_lanmu    # 删除指定栏目
```

### 评论功能
```http
GET  /api/dwebPinglun     # 获取文章评论列表
POST /api/dwebPinglun     # 发表新评论
```

### 用户交互
```http
POST /api/userArticleInfo # 获取用户对文章的交互状态
POST /api/articleLike     # 切换文章点赞状态
POST /api/articleFavor    # 切换文章收藏状态
```

### 系统测试
```http
GET /api/test_redis          # Redis连接测试
GET /api/test_celery         # 任务队列测试
GET /api/check_batch_status_api # 批量任务状态查询
```

## 项目结构

```
star_blog/
├── api/                 # API路由和接口定义
│   └── routes.go       # 路由配置
├── cmd/                # 可执行程序
│   └── worker.go       # 异步任务Worker
├── config/             # 配置管理
│   └── config.go       # 配置结构和加载
├── handlers/           # HTTP请求处理器
│   ├── auth.go         # 用户认证
│   ├── article.go      # 文章管理
│   ├── category.go     # 栏目管理
│   ├── comment.go      # 评论系统
│   ├── interaction.go  # 用户交互
│   ├── response.go     # 响应格式
│   └── test.go         # 测试接口
├── middleware/         # 中间件
│   ├── auth.go         # 认证中间件
│   ├── cors.go         # CORS处理
│   ├── logger.go       # 日志中间件
│   └── ratelimit.go    # 限流中间件
├── migrations/         # 数据库迁移
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
├── models/             # 数据模型
│   └── models.go       # GORM模型定义
├── services/           # 业务逻辑服务
│   ├── cache.go        # 缓存服务
│   ├── queue.go        # 队列服务
│   └── tasks.go        # 任务定义
├── utils/              # 工具函数
│   ├── database.go     # 数据库连接
│   ├── jwt.go          # JWT工具
│   ├── logger.go       # 日志工具
│   └── redis.go        # Redis连接
├── docker/             # Docker相关文件
├── .env.example        # 环境变量模板
├── docker-compose.yml  # 容器编排
├── Dockerfile         # 镜像构建
├── Makefile          # 构建脚本
├── nginx.conf        # Nginx配置
├── go.mod            # Go模块依赖
└── main.go           # 应用程序入口
```

## 配置说明

### 环境变量配置

参考 `.env.example` 文件配置以下环境变量：

```bash
# 数据库配置
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=star_blog

# Redis配置
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT配置
JWT_SECRET=your_secret_key
JWT_EXPIRES_HOURS=24

# 服务器配置
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# 其他配置...
```

## 部署说明

### 容器化部署（推荐）

系统提供完整的Docker容器化方案：

- **API服务**: 主应用程序容器
- **Worker**: 异步任务处理容器
- **Redis**: 缓存和队列存储
- **Nginx**: 反向代理和静态文件服务

### 快速部署
```bash
# 拉取代码
git clone <repository>
cd star_blog

# 配置环境变量
cp .env.example .env
# 编辑 .env 文件

# 一键部署
make deploy
```

## 许可证

[MIT License](LICENSE)

## 技术支持

如有问题请提交Issue或联系维护者。
