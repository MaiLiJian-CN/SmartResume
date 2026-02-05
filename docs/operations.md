# 项目操作文档（V1）

本文档作为项目接口规范与数据库结构对齐说明，确保前后端一致。

## 数据库结构

数据库名：`Resume`

### users

- `id` BIGINT UNSIGNED PK
- `email` VARCHAR(255) UNIQUE
- `password_hash` VARCHAR(255)
- `nickname` VARCHAR(64)
- `created_at` TIMESTAMP

### resumes

- `id` BIGINT UNSIGNED PK
- `user_id` BIGINT UNSIGNED FK -> users.id
- `title` VARCHAR(255)
- `content` JSON
- `created_at` TIMESTAMP
- `updated_at` TIMESTAMP

### ai_reports

- `id` BIGINT UNSIGNED PK
- `resume_id` BIGINT UNSIGNED FK -> resumes.id
- `user_id` BIGINT UNSIGNED FK -> users.id
- `analysis` MEDIUMTEXT
- `created_at` TIMESTAMP

SQL 迁移：`backend/storage/migrations/001_init.sql`

## API 接口规范

### 统一响应格式

```json
{ "code": 0, "message": "ok", "data": {} }
```

### 错误示例

```json
{ "code": 400, "message": "invalid payload" }
```

### 鉴权规则

- 需要登录的接口必须携带 `Authorization: Bearer <token>`
- 未登录返回：`{ "code": 401, "message": "missing token" }` 或 `{ "code": 401, "message": "invalid token" }`

### Auth

- `POST /api/auth/register`
- 请求字段：
- `email` string
- `password` string
- `nickname` string
- 成功响应 data：
- `token` string
- `user` object

- `POST /api/auth/login`
- 请求字段：
- `email` string
- `password` string
- 成功响应 data：
- `token` string
- `user` object

### Resume

- `GET /api/resumes`
- 说明：获取当前用户简历列表
- 成功响应 data：
- `items` array
- `items[].id` number
- `items[].title` string
- `items[].content` object
- `items[].created_at` string
- `items[].updated_at` string

- `POST /api/resumes`
- 说明：新建简历
- 请求字段：
- `title` string
- `content` object
- 成功响应 data：
- `item` object

- `GET /api/resumes/:id`
- 说明：获取单个简历
- 成功响应 data：
- `item` object

- `PUT /api/resumes/:id`
- 说明：更新简历
- 请求字段：
- `title` string
- `content` object
- 成功响应 data：
- `item` object

### AI

- `POST /api/ai/analyze`
- 说明：分析简历
- 请求字段：
- `resume_id` number（可选）
- `content` object
- 成功响应 data：
- `analysis` string

## 前端页面与接口映射

- 登录页：`frontend/src/views/Login.vue`
- 调用：`POST /api/auth/login`

- 注册页：`frontend/src/views/Register.vue`
- 调用：`POST /api/auth/register`

- 简历列表：`frontend/src/views/Dashboard.vue`
- 调用：`GET /api/resumes`

- 简历编辑：`frontend/src/views/ResumeEditor.vue`
- 调用：`GET /api/resumes/:id`
- 调用：`POST /api/resumes`
- 调用：`PUT /api/resumes/:id`
- 调用：`POST /api/ai/analyze`
