# SmartResume

单仓库结构：前端 + 后端 + 文档。

## 目录

- `frontend/`: Vue2 前端
- `backend/`: Go 后端
- `docs/`: 接口与数据结构说明
  - `docs/operations.md`: 项目操作与对齐文档

## 启动（开发）

后端：

```bash
cd backend
# 需要先安装依赖：go get github.com/gin-gonic/gin github.com/golang-jwt/jwt/v5 golang.org/x/crypto/bcrypt gorm.io/driver/mysql gorm.io/gorm gorm.io/datatypes
# 然后运行
cp .env.example .env
go run ./cmd
```

前端：

```bash
cd frontend
npm install
npm run serve
```

## 约定

- 接口统一前缀：`/api`
- 鉴权：`Authorization: Bearer <token>`
- 简历内容：JSON 存储
