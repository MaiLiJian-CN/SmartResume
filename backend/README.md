# SmartResume Backend

## 运行

1. 复制环境变量：

```bash
cp .env.example .env
```

2. 运行：

```bash
go run ./cmd
```

## 目录结构

- `cmd/`: 入口
- `config/`: 配置加载
- `internal/handlers/`: 控制器
- `internal/middleware/`: 中间件
- `internal/models/`: 数据模型
- `internal/router/`: 路由
- `storage/migrations/`: SQL 迁移
