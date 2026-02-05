# API 契约（V1）

统一响应：

```json
{ "code": 0, "message": "ok", "data": {} }
```

错误示例：

```json
{ "code": 400, "message": "invalid payload" }
```

## Auth

### POST /api/auth/register

请求：

```json
{ "email": "a@b.com", "password": "123456", "nickname": "张三" }
```

响应：

```json
{ "code": 0, "message": "ok", "data": { "token": "...", "user": { "id": 1, "email": "a@b.com", "nickname": "张三" } } }
```

### POST /api/auth/login

请求：

```json
{ "email": "a@b.com", "password": "123456" }
```

响应同上。

## Resume

鉴权：`Authorization: Bearer <token>`

### GET /api/resumes

响应：

```json
{ "code": 0, "message": "ok", "data": { "items": [ { "id": 1, "title": "简历1", "content": { }, "created_at": "2026-02-05T10:00:00Z", "updated_at": "2026-02-05T10:00:00Z" } ] } }
```

### POST /api/resumes

请求：

```json
{ "title": "简历1", "content": { "basic": { "name": "张三" } } }
```

### GET /api/resumes/:id

响应：

```json
{ "code": 0, "message": "ok", "data": { "item": { "id": 1, "title": "简历1", "content": { }, "created_at": "2026-02-05T10:00:00Z", "updated_at": "2026-02-05T10:00:00Z" } } }
```

### PUT /api/resumes/:id

请求同 POST，响应同 GET。

## AI

### POST /api/ai/analyze

请求：

```json
{ "resume_id": 1, "content": { } }
```

`resume_id` 可选，不传则仅返回分析结果。

响应：

```json
{ "code": 0, "message": "ok", "data": { "analysis": "..." } }
```
