# SmartResume

单仓库结构：前端 + 后端 + 文档。

## 目录

- `frontend/`: Vue2 前端
- `backend/`: Go 后端
- `docs/`: 接口与数据结构说明
  - `docs/operations.md`: 项目操作与对齐文档
- `init.sh`: 初始化脚本（MySQL 迁移 + 模板种子）
- `smartset.sh`: 一键启动/停止（前后端）

## 初始化（首次运行）

要求：

- MySQL 8.0
- Go 1.20+（建议）
- Node 16/18/20（Vue2）

执行数据库迁移并导入模板：

```bash
DB_USER=many DB_PASS=Welcome12 ./init.sh
```

备注：

- 迁移文件在 `backend/storage/migrations/*.sql`（可重复执行）
- 模板种子在 `backend/storage/templates/*.json`

## 启动（开发/部署）

后端：

```bash
cd backend
cp .env.example .env
go run ./cmd
```

前端：

```bash
cd frontend
npm install
npm run serve
```

或使用脚本后台启动：

```bash
./smartset.sh start
./smartset.sh status
./smartset.sh logs
```

## 约定

- 接口统一前缀：`/api`
- 鉴权：`Authorization: Bearer <token>`
- 简历内容：V2（模块化）JSON 存储

## 导出 PDF（中文字体）

服务端导出 PDF 依赖系统安装中文字体，否则中文会变方框。Ubuntu 建议安装：

```bash
sudo apt update
sudo apt install -y fonts-noto-cjk fonts-noto-cjk-extra
sudo fc-cache -fv
```
