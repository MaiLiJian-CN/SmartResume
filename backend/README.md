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

## 关键环境变量

- `MYSQL_DSN`: MySQL DSN（例：`many:Welcome12@tcp(127.0.0.1:3306)/smart_resume?parseTime=true`）
- `JWT_SECRET`: JWT 签名密钥（生产必须设置）
- `PUBLIC_BASE_URL`: 预览/导出渲染时用于拼接头像与 uploads 资源的外网基址
  - 例：`http://115.190.126.145:8088`

## 模板（数据库化 + 流水线导入）

模板种子文件放在 `storage/templates/*.json`，启动服务时如果模板表为空会自动导入。

在 CI/CD 里可用命令显式导入/更新（按 `id` upsert）：

```bash
go run ./cmd/seed_templates --dir ./storage/templates
```

## 简历预览/导出

- `GET /api/resumes/:id/preview`: 返回 HTML（用于 iframe `srcdoc` 预览）
- `GET /api/resumes/:id/export`: 后端使用 headless Chrome 导出 PDF（A4，自动分页）

生产部署注意：

- 服务器必须安装中文字体（否则 PDF 中文是方框）
  - Ubuntu：`apt install -y fonts-noto-cjk fonts-noto-cjk-extra && fc-cache -fv`

## 目录结构

- `cmd/`: 入口
- `config/`: 配置加载
- `internal/handlers/`: 控制器
- `internal/middleware/`: 中间件
- `internal/models/`: 数据模型
- `internal/router/`: 路由
- `storage/migrations/`: SQL 迁移
