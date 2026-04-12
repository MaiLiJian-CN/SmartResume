# SmartResume Frontend Agent Notes

更新时间：2026-03-04  
适用范围：`/frontend`（已按仓库 `docs/` 与后端实际实现对齐）

## 1. 项目定位

- 这是一个前后端分离的 AI 简历系统前端。
- 前端职责：
  - 登录/注册与鉴权态维护
  - 简历列表与编辑（V2 模块化）
  - 模板选择与默认模板偏好
  - 点评列表与提交
  - 简历预览（HTML）与导出（PDF）

## 2. 技术栈与运行

- 技术栈：Vue2 + Vue Router + Vuex + Element-UI + Axios
- 启动：
  - `npm install`
  - `npm run serve`
- 默认端口：`8088`
- 开发代理（`vue.config.js`）：
  - `/api` -> `http://localhost:8080`
  - `/uploads` -> `http://localhost:8080`

## 3. 目录结构（前端）

```text
frontend/
  public/
    index.html
    templates/*.svg
  src/
    api/
      http.js        # axios实例，自动注入 Bearer token
      auth.js
      resume.js
      templates.js
      upload.js
      reviews.js
    components/
      RichTextEditor.vue
    router/
      index.js       # 路由 + 前置守卫
    store/
      index.js       # token 持久化
    styles/
      base.css
    views/
      Login.vue
      Register.vue
      Dashboard.vue
      ResumeEditor.vue
    App.vue
    main.js
```

## 4. 全局约定

### 4.1 API 统一响应

- 必须以 `code` 判断成功，不要只看 HTTP 状态码。
- 成功格式：

```json
{ "code": 0, "message": "ok", "data": {} }
```

### 4.2 鉴权

- 受保护接口必须带：`Authorization: Bearer <token>`
- token 存储在：
  - `store.state.token`
  - `localStorage.token`
- `src/api/http.js` 会在请求拦截器自动注入 token。

### 4.3 路由守卫

- 需要登录：`/dashboard`、`/resume/:id?`
- 已登录访问 `/login`、`/register` 会跳转到 `/dashboard`

## 5. 与 docs 对齐的接口清单（前端实际使用）

- Auth
  - `POST /api/auth/register`
  - `POST /api/auth/login`
- Resumes（需鉴权）
  - `GET /api/resumes`
  - `POST /api/resumes`
  - `GET /api/resumes/:id`
  - `PUT /api/resumes/:id`
  - `GET /api/resumes/:id/preview`
  - `GET /api/resumes/:id/export`
  - `POST /api/resumes/preview`（代码已实现，用于编辑页实时预览）
- Templates
  - `GET /api/templates`
- Upload（需鉴权）
  - `POST /api/upload/avatar`
- Reviews（需鉴权）
  - `GET /api/reviews`
  - `POST /api/reviews`
- AI（需鉴权）
  - `POST /api/ai/analyze`

## 6. 页面职责与流程

### 6.1 Login / Register

- 前端做邮箱正则校验与必填校验。
- 成功后写 token，跳转 Dashboard。
- 后端还有 3 分钟窗口防爆破策略（5 次失败锁 5 分钟）。

### 6.2 Dashboard

- 页面初始化并行拉取：
  - 简历列表
  - 模板列表
  - 点评列表
- 可执行操作：
  - 新建简历（带默认模板）
  - 进入简历编辑页
  - 设置默认模板（`localStorage.preferredTemplateId`）
  - 提交点评

### 6.3 ResumeEditor（核心页）

- 新建模式：
  - 支持从 `query.template` 或 `preferredTemplateId` 载入模板内容
- 编辑模式：
  - 通过 `GET /api/resumes/:id` 回填
- 保存：
  - 新建：`POST /api/resumes`
  - 更新：`PUT /api/resumes/:id`
- 预览：
  - 实时预览：`POST /api/resumes/preview`（根据当前表单内容）
  - 已保存预览：`GET /api/resumes/:id/preview`
- 导出：
  - `GET /api/resumes/:id/export`（blob 下载）
- AI 分析：
  - `POST /api/ai/analyze`
- 头像上传：
  - `POST /api/upload/avatar`，返回 URL 写回 `content.basic.avatar_url`

## 7. 简历数据结构（V2）

编辑器核心结构：

- `content.schema_version = 2`
- `content.basic`
  - `name/gender/age/experience/phone/email/avatar_url`
- `content.modules[]`
  - `list` 模块：
    - `items[]`：`time/org/role/detail_html/detail_style`
  - `text` 模块：
    - `content_html/content_style`
- `content.settings`
  - `template_id`
  - `page_fit_scale`

说明：
- `ResumeEditor.vue` 里 `normalizeContent()` 会补齐缺省字段，避免后端返回部分字段时编辑器崩溃。

## 8. 富文本组件说明

`src/components/RichTextEditor.vue`：

- 基于 `contenteditable` + `document.execCommand`
- 支持字号、行距、基础格式、列表、链接
- `v-model` 输出 HTML（存储前由后端清洗防 XSS）
- 粘贴默认转纯文本，减少样式污染

## 9. 前后端联调关键点

- 头像预览/导出是否正常，依赖后端渲染绝对 URL：
  - 生产环境必须配置后端 `PUBLIC_BASE_URL`
  - 若反代部署，需正确透传 `X-Forwarded-Proto/Host` 或 Origin
- PDF 导出由后端 headless Chrome 完成，服务器需安装中文字体（详见 `docs/operations.md`）。

## 10. 后续 AI 常用修改入口

- 新增接口：`src/api/*.js`
- 新增页面：`src/views/*.vue` + `src/router/index.js`
- 调整鉴权：`src/store/index.js`、`src/api/http.js`、`src/router/index.js`
- 扩展简历 schema：
  - `ResumeEditor.vue` 的 `defaultV2()`、`normalizeContent()`、模块编辑 UI
- 扩展富文本能力：
  - `src/components/RichTextEditor.vue`

## 11. 接手建议

1. 先读 `src/views/ResumeEditor.vue`（业务复杂度最高）。
2. 再读 `src/api/resume.js` 对照 `docs/api.md` 与后端 `internal/router/router.go`。
3. 最后读 `src/views/Dashboard.vue`（入口聚合页）。
