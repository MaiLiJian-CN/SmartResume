# API 契约（V2）

统一响应（注意：业务错误也会返回 HTTP 200，具体看 `code`）：

```json
{ "code": 0, "message": "ok", "data": {} }
```

错误示例：

```json
{ "code": 400, "message": "invalid payload" }
```

鉴权：

- 需要登录的接口必须携带 `Authorization: Bearer <token>`

## Auth

### POST /api/auth/register

请求：

```json
{ "email": "a@b.com", "password": "123456", "nickname": "张三" }
```

校验：

- `email` 必须为合法邮箱格式
- `email/password/nickname` 不能为空

响应（成功）：

```json
{ "code": 0, "message": "ok", "data": { "token": "...", "user": { "id": 1, "email": "a@b.com", "nickname": "张三" } } }
```

### POST /api/auth/login

请求：

```json
{ "email": "a@b.com", "password": "123456" }
```

校验：

- `email` 必须为合法邮箱格式
- 登录失败计数采用“3 分钟窗口”：
  - 如果距离上次失败超过 3 分钟，失败次数重置为 1
  - 3 分钟内失败达到 5 次，锁定 5 分钟

响应（失败示例）：

```json
{ "code": 401, "message": "invalid credentials" }
```

锁定示例：

```json
{ "code": 429, "message": "too many failed attempts, try again later" }
```

## Resume

鉴权：`Authorization: Bearer <token>`

### GET /api/resumes

响应：

```json
{ "code": 0, "message": "ok", "data": { "items": [ { "id": 1, "title": "简历1", "schema_version": 2, "template_id": "classic", "content": {}, "created_at": "...", "updated_at": "..." } ] } }
```

### POST /api/resumes

请求：

```json
{ "title": "简历1", "content": { "schema_version": 2, "basic": { "name": "张三" }, "modules": [], "settings": { "template_id": "classic" } } }
```

说明：

- `content` 支持 v1/v2 混合输入，后端会规范化存储为 v2
- 富文本字段（`detail_html/content_html`）会在后端进行清洗以避免存储型 XSS

### GET /api/resumes/:id

响应：

```json
{ "code": 0, "message": "ok", "data": { "item": { "id": 1, "title": "简历1", "schema_version": 2, "template_id": "classic", "content": {}, "created_at": "...", "updated_at": "..." } } }
```

### PUT /api/resumes/:id

请求同 POST，响应同 GET。

### GET /api/resumes/:id/preview

返回 HTML（给前端用 iframe `srcdoc` 预览）：

```json
{ "code": 0, "message": "ok", "data": { "html": "<!doctype html>..." } }
```

头像与 uploads 资源：

- 后端会将 `basic.avatar_url` 转换为可访问的绝对 URL
- 生产环境建议配置 `PUBLIC_BASE_URL`，避免出现 `localhost` 导致前端加载失败

### GET /api/resumes/:id/export

返回 PDF（二进制）：

- `Content-Type: application/pdf`
- `Content-Disposition: attachment; filename="resume-<id>.pdf"`

说明：

- A4 纸张，内容超出自动分页
- 服务器必须安装中文字体，否则中文会变方框

## Templates

### GET /api/templates

说明：获取简历模板列表（缩略图 + 默认内容模板）。

## Upload

### POST /api/upload/avatar

鉴权：需要

表单：`multipart/form-data`，字段名 `file`，可选字段：

- `scope`: `profile`（默认）| `resume`
- `resume_id`: 当 `scope=resume` 时使用

响应：

```json
{ "code": 0, "message": "ok", "data": { "url": "/uploads/user/1/profile/profile.jpg", "filename": "profile.jpg" } }
```

## Reviews（点评）

### GET /api/reviews

鉴权：需要

响应：点评列表（含用户昵称、时间、内容）。

### POST /api/reviews

鉴权：需要

请求：

```json
{ "content": "体验很好，希望增加更多模板" }
```

响应：创建后的点评。

## AI

### POST /api/ai/analyze

鉴权：需要

请求：

```json
{ "resume_id": 1, "content": {} }
```

`resume_id` 可选，不传则仅返回分析结果。

