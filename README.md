# 体力系统 (Stamina System)

基于时间戳懒加载计算模型的双层体力条系统，采用Go语言开发，具有高性能、高可用、易扩展的特点。

## 🎯 项目特性

### 核心功能
- **双层体力条系统**：主体力条（240上限）+ 备用体力条（480上限）
- **时间戳懒加载计算**：基于时间差的实时体力恢复，无需后台定时任务
- **智能恢复机制**：每分钟恢复1点，优先恢复主体力条，支持溢出冻结
- **原子操作保证**：使用 Redis 事务和乐观锁确保数据一致性
- **事件驱动架构**：支持体力变化事件发布和异步处理

### 技术特性
- **高性能**：单次查询 < 50ms，支持 10,000+ QPS
- **高可用**：99.9% 可用性，支持 Redis 集群和故障恢复
- **强一致性**：实时计算保证数据准确性
- **可扩展性**：水平扩展，易于添加新功能
- **可观测性**：完整的监控、日志和链路追踪

## 📋 系统架构

```
┌─────────────────────────────────────────────────────────┐
│                     客户端层                              │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐      │
│  │   Web App   │  │ Mobile App  │  │   Game App  │      │
│  └─────────────┘  └─────────────┘  └─────────────┘      │
└─────────────────────┬───────────────────────────────────┘
                      │ HTTP/HTTPS
┌─────────────────────┼───────────────────────────────────┐
│                  应用服务层                               │
│  ┌─────────────────┴───────────────────────────────┐    │
│  │           Stamina Service Cluster               │    │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐         │    │
│  │  │Instance1│  │Instance2│  │Instance3│         │    │
│  │  └─────────┘  └─────────┘  └─────────┘         │    │
│  └─────────────────┬───────────────────────────────┘    │
└─────────────────────┼───────────────────────────────────┘
                      │
┌─────────────────────┼───────────────────────────────────┐
│                  数据存储层                               │
│  ┌─────────────────┴───────────────────────────────┐    │
│  │              Redis Cluster                      │    │
│  │  ┌─────────┐  ┌─────────┐  ┌─────────┐         │    │
│  │  │ Master1 │  │ Master2 │  │ Master3 │         │    │
│  │  │ Slave1  │  │ Slave2  │  │ Slave3  │         │    │
│  │  └─────────┘  └─────────┘  └─────────┘         │    │
│  └─────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────┘
```

## 🚀 快速开始

### 环境要求
- Go 1.21+
- Redis 7.0+
- Docker & Docker Compose (可选)

### 本地开发

1. **克隆项目**
```bash
git clone https://github.com/your-org/stamina-system.git
cd stamina-system
```

2. **启动 Redis**
```bash
# 使用 Docker
docker run -d --name redis -p 6379:6379 redis:7.0-alpine

# 或使用 Docker Compose
docker-compose up -d redis
```

3. **配置环境**
```bash
cp config/config.example.yaml config/config.yaml
# 编辑配置文件，设置 Redis 连接信息
```

4. **安装依赖**
```bash
go mod download
```

5. **编译项目**
```bash
# 方法一：编译到 bin 目录（推荐）
go build -o bin/server cmd/server/main.go

# 方法二：编译到当前目录
go build -o stamina-system cmd/server/main.go

# 方法三：使用 Makefile（如果存在）
make build

# 注意：不能使用 go build . 因为 main.go 不在根目录
```

6. **运行服务**
```bash
# 方法一：直接运行源码
go run cmd/server/main.go

# 方法二：运行编译后的二进制文件
./bin/server

# 方法三：指定配置文件
./bin/server -config config/config.yaml
```

7. **验证服务**
```bash
curl http://localhost:8080/health
```

### Docker 部署

```bash
# 构建镜像
docker build -t stamina-system:latest .

# 启动完整服务
docker-compose up -d

# 查看服务状态
docker-compose ps
```

## 🔧 编译说明

### 为什么不能使用 `go build .`？

本项目采用标准的 Go 项目布局，`main.go` 文件位于 `cmd/server/` 目录下，而不是项目根目录。因此：

- ❌ **错误方式**: `go build .` 
  - 错误信息：`no Go files in /path/to/stamina-system`
  - 原因：根目录下没有 Go 源文件

- ✅ **正确方式**: `go build cmd/server/main.go` 或 `go build -o bin/server cmd/server/main.go`

### 项目结构说明

```
stamina-system/
├── cmd/server/main.go    # 主程序入口
├── internal/             # 内部包
├── pkg/                  # 公共包
└── go.mod               # 模块定义
```

这种布局的优势：
- 🎯 **清晰的职责分离**：主程序、内部逻辑、公共组件分离
- 🚀 **支持多个可执行文件**：可以在 `cmd/` 下放置多个应用
- 📦 **标准 Go 项目布局**：符合 Go 社区最佳实践

### 推荐的编译命令

```bash
# 开发环境：编译到 bin 目录
go build -o bin/server cmd/server/main.go

# 生产环境：添加构建信息
go build -ldflags "-X main.Version=v1.0.0 -X main.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)" -o bin/server cmd/server/main.go

# 交叉编译（Linux）
GOOS=linux GOARCH=amd64 go build -o bin/server-linux cmd/server/main.go
```

## 📖 API 文档

### 核心接口

#### 获取用户体力
```http
GET /api/v1/stamina/{userID}
```

**响应示例：**
```json
{
  "stamina_a": 200,
  "stamina_b": 450,
  "max_stamina_a": 240,
  "max_stamina_b": 480,
  "next_regen_at": 1677610060,
  "is_frozen": false,
  "last_updated": 1677610000
}
```

#### 消耗体力
```http
POST /api/v1/stamina/{userID}/consume
Content-Type: application/json

{
  "amount": 50,
  "reason": "battle"
}
```

#### 体力转移
```http
POST /api/v1/stamina/{userID}/transfer
Content-Type: application/json

{
  "amount": 100
}
```

### 完整 API 文档
详细的 API 文档请参考：[API Documentation](docs/api.md)

## 🏗️ 项目结构

```
stamina-system/
├── cmd/                    # 应用入口
│   └── server/
│       └── main.go
├── internal/               # 内部模块
│   ├── config/            # 配置管理
│   ├── handler/           # HTTP 处理器
│   ├── service/           # 业务逻辑
│   ├── repository/        # 数据访问
│   ├── event/             # 事件处理
│   ├── middleware/        # 中间件
│   └── model/             # 数据模型
├── pkg/                   # 公共包
│   ├── redis/             # Redis 客户端
│   ├── logger/            # 日志组件
│   ├── metrics/           # 监控指标
│   └── utils/             # 工具函数
├── api/                   # API 定义
├── docs/                  # 项目文档
│   ├── 01-需求评估.md
│   ├── 02-项目架构设计.md
│   ├── 03-核心模块设计.md
│   └── 04-需求验证方案.md
├── scripts/               # 脚本文件
├── deployments/           # 部署配置
├── tests/                 # 测试文件
│   ├── unit/              # 单元测试
│   ├── integration/       # 集成测试
│   ├── benchmark/         # 基准测试
│   └── e2e/               # 端到端测试
├── config/                # 配置文件
├── docker-compose.yml     # Docker Compose 配置
├── Dockerfile             # Docker 镜像构建
├── Makefile              # 构建脚本
└── README.md             # 项目说明
```

## 🧪 测试

### 运行所有测试
```bash
make test
```

### 单元测试
```bash
go test -v -race ./internal/...
```

### 集成测试
```bash
go test -v -tags=integration ./tests/integration/...
```

### 性能测试
```bash
go test -v -bench=. -benchmem ./tests/benchmark/...
```

### 代码覆盖率
```bash
make coverage
```

## 📊 监控和运维

### 健康检查
```bash
curl http://localhost:8080/health
```

### 监控指标
访问 Prometheus 指标：
```bash
curl http://localhost:9090/metrics
```

### 日志查看
```bash
# 查看应用日志
docker-compose logs -f stamina-service

# 查看 Redis 日志
docker-compose logs -f redis
```

## 🔧 配置说明

### 主要配置项

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  read_timeout: 30s
  write_timeout: 30s

redis:
  endpoints:
    - "localhost:6379"
  password: ""
  db: 0
  pool_size: 100

stamina:
  max_stamina_a: 240      # 主体力条上限
  max_stamina_b: 480      # 备用体力条上限
  regen_rate: 60s         # 恢复速率（每60秒1点）
  default_ttl: 24h        # 数据默认过期时间

log:
  level: "info"
  format: "json"
  output_path: "stdout"
```

完整配置说明请参考：[Configuration Guide](docs/configuration.md)

## 🚀 部署指南

### 生产环境部署

1. **准备环境**
   - Redis 集群（推荐 3 主 3 从）
   - 负载均衡器（Nginx/HAProxy）
   - 监控系统（Prometheus + Grafana）

2. **部署应用**
```bash
# 使用 Docker
docker run -d \
  --name stamina-service \
  -p 8080:8080 \
  -e REDIS_ENDPOINTS="redis1:6379,redis2:6379,redis3:6379" \
  stamina-system:latest

# 使用 Kubernetes
kubectl apply -f deployments/k8s/
```

3. **配置监控**
```bash
# 部署 Prometheus
kubectl apply -f deployments/monitoring/prometheus.yaml

# 部署 Grafana
kubectl apply -f deployments/monitoring/grafana.yaml
```

详细部署指南请参考：[Deployment Guide](docs/deployment.md)

## 📈 性能基准

### 基准测试结果

| 操作类型 | QPS | 平均延迟 | P95延迟 | P99延迟 |
|---------|-----|---------|---------|---------|
| 获取体力 | 15,000 | 25ms | 45ms | 80ms |
| 消耗体力 | 12,000 | 35ms | 65ms | 120ms |
| 体力转移 | 10,000 | 40ms | 75ms | 150ms |

### 并发测试
- **并发用户数**：1,000
- **测试时长**：10分钟
- **成功率**：99.95%
- **错误率**：< 0.05%

## 🤝 贡献指南

### 开发流程

1. Fork 项目
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送分支 (`git push origin feature/amazing-feature`)
5. 创建 Pull Request

### 代码规范

- 遵循 Go 官方代码规范
- 使用 `gofmt` 格式化代码
- 添加必要的单元测试
- 更新相关文档

### 提交规范

```
type(scope): description

[optional body]

[optional footer]
```

类型：
- `feat`: 新功能
- `fix`: 修复 bug
- `docs`: 文档更新
- `style`: 代码格式调整
- `refactor`: 代码重构
- `test`: 测试相关
- `chore`: 构建过程或辅助工具的变动

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

## 🙋‍♂️ 支持

### 问题反馈
如果您遇到问题或有建议，请：
1. 查看 [FAQ](docs/faq.md)
2. 搜索现有 [Issues](https://github.com/your-org/stamina-system/issues)
3. 创建新的 Issue

### 联系方式
- 邮箱：support@your-org.com
- 文档：[项目文档](docs/)
- 社区：[讨论区](https://github.com/your-org/stamina-system/discussions)

## 🗺️ 路线图

### v1.0.0 (当前版本)
- ✅ 双层体力条系统
- ✅ 时间戳懒加载计算
- ✅ Redis 集群支持
- ✅ 事件驱动架构

### v1.1.0 (计划中)
- 🔄 GraphQL API 支持
- 🔄 多租户支持
- 🔄 体力恢复加速道具
- 🔄 体力历史记录

### v2.0.0 (未来版本)
- 📋 多种体力类型
- 📋 体力交易系统
- 📋 AI 驱动的体力推荐
- 📋 区块链集成

---

**体力系统** - 为您的应用提供高性能、可扩展的体力管理解决方案 🚀