# SmartResume Agent Notes

本文档用于让后续接手的开发/维护 Agent 在最短时间内理解项目现状、约定与进度（以仓库 `/root/SmartResume` 为准）。

更新时间：2026-02-06

## 1. 项目概览

- 目标：提供可编辑的 AI 简历系统（模块化编辑、多模板、AI 分析、预览与 PDF 导出、用户点评）。
- 技术栈：
  - 后端：Go + Gin + GORM + MySQL 8.0
  - 前端：Vue2 + Element-UI + Axios（`/api` 代理）
  - PDF：后端 headless Chrome（chromedp）按 A4 导出，内容超出自动分页

## 2. 代码结构

- `backend/`
  - `cmd/`：后端入口与工具
    - `cmd/main.go`：HTTP 服务入口
    - `cmd/seed_templates/`：模板种子导入（upsert）
    - `cmd/migrate_resumes_v2/`：旧简历 v1 -> v2 迁移工具
  - `config/`：配置加载（含 `PUBLIC_BASE_URL`）
  - `internal/router/`：路由注册（统一 `/api` 前缀）
  - `internal/handlers/`：业务接口（auth/resume/templates/upload/reviews/export）
  - `internal/services/`：DB、简历 v2 规范化、HTML 清洗、PDF 渲染、模板导入等
  - `storage/migrations/`：SQL 迁移（可重复执行）
  - `storage/templates/`：模板 JSON 种子
  - `storage/uploads/`：上传目录（头像等），通过路由 `/uploads/...` 静态服务
- `frontend/`
  - `src/views/`：页面（Login/Register/Dashboard/ResumeEditor）
  - `src/api/`：接口封装（auth/resume/templates/upload/reviews）
  - `src/components/RichTextEditor.vue`：富文本编辑器（contenteditable + toolbar）
- `docs/`
  - `docs/api.md`：API 契约（V2）
  - `docs/schema.md`：数据库结构（V2）
  - `docs/operations.md`：初始化/部署/运行操作（V2）

## 3. 运行与初始化

### 3.1 初始化数据库与模板（推荐）

仓库根目录脚本：

```bash
DB_USER=many DB_PASS=Welcome12 ./init.sh
```

脚本行为：

- 创建数据库 `smart_resume`
- 顺序执行 `backend/storage/migrations/*.sql`
- 执行 `go run ./backend/cmd/seed_templates --dir ./backend/storage/templates`

### 3.2 启动/停止

推荐使用：

```bash
./smartset.sh start
./smartset.sh status
./smartset.sh logs
./smartset.sh stop
```

或分别启动：

```bash
cd backend && go run ./cmd
cd frontend && npm run serve
```

## 4. 关键约定与坑位

### 4.1 API 返回格式

所有接口统一 JSON 返回，业务错误也可能是 HTTP 200，必须以 `code` 判断：

```json
{ "code": 0, "message": "ok", "data": {} }
```

### 4.2 鉴权

- 需要登录的接口必须带 `Authorization: Bearer <token>`

### 4.3 登录校验与锁定策略

- 邮箱格式校验：后端强校验，前端也有校验
- 防爆破：3 分钟窗口内累计 5 次失败锁定 5 分钟
  - DB 字段：`login_fail_count`、`last_login_fail_at`、`locked_until`

### 4.4 简历内容 Schema（V2）

- `content.schema_version = 2`
- `content.basic`：基础信息（姓名/性别/年龄/经验/手机/邮箱/头像等）
- `content.modules`：模块数组
  - `list` 模块：一条 item 两行含义
    - line1: `time/org/role`
    - line2: `detail_html`（富文本）
  - `text` 模块：
    - `content_html`（富文本）
- 模块标题不写死，用户可编辑
- 富文本：后端会清洗 HTML（避免存储型 XSS）

### 4.5 预览/导出与头像 URL

- 预览：`GET /api/resumes/:id/preview` 返回 HTML（前端用 `iframe srcdoc` 展示）
- 导出：`GET /api/resumes/:id/export` 返回 PDF（二进制）
- 头像经常“预览缺失”的根因是 baseURL 生成错误导致 `<img src>` 出现 `localhost`。
  - 生产环境必须配置后端 `PUBLIC_BASE_URL`（外网可访问的域名/IP），用于渲染绝对 URL。

### 4.6 PDF 中文字体

后端导出 PDF 使用 headless Chrome，服务器必须安装中文字体，否则中文会变方框。

Ubuntu：

```bash
sudo apt update
sudo apt install -y fonts-noto-cjk fonts-noto-cjk-extra
sudo fc-cache -fv
```

## 5. 已实现接口清单（V2）

- Health
  - `GET /healthz`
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
- Templates
  - `GET /api/templates`
- Upload（需鉴权）
  - `POST /api/upload/avatar`
- Reviews（需鉴权）
  - `GET /api/reviews`
  - `POST /api/reviews`
- AI（需鉴权）
  - `POST /api/ai/analyze`

## 6. 当前进度（里程碑）

- 完成：简历 v2 模块化编辑（list/text），模块增删/排序/开关
- 完成：富文本编辑器（字号/行距/基础格式）
- 完成：模板体系（DB 存储 + seed 导入）
- 完成：头像上传（本地存储 + /uploads 静态访问）
- 完成：点评功能（列表+提交）
- 完成：登录注册校验 + 防爆破锁定（3 分钟窗口）
- 完成：预览（HTML）与导出（后端 PDF，A4 自动分页）
- 完成：服务器安装 CJK 字体，修复 PDF 中文方框

## 7. 待办/建议下一步

- 头像预览/导出稳定性：
  - 确保生产环境设置 `PUBLIC_BASE_URL`
  - 若走反向代理，确认 `X-Forwarded-Proto/Host` 或正确的 `Origin`
- 增强“忘记密码/重置密码”流程（当前没有用户自助重置接口）
- 模板流水化：
  - 将 `RenderResumeHTML` 做成按 `template_id` 分派的 renderer registry
  - 前端模板新增流程（模板预览、模板字段约束、模板版本管理）

