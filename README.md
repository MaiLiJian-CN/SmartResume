# SmartResume

SmartResume 是一个面向求职场景的 AI 简历系统，支持账号体系、模块化简历编辑、模板切换、实时预览、后端 PDF 导出、头像上传和 AI 简历分析。

项目采用前后端分离架构：
- 前端：`Vue 2 + Vue Router + Vuex + Element UI + Axios`
- 后端：`Go + Gin + GORM + MySQL 8.0`
- AI：`火山方舟 Ark Runtime / 豆包模型`，内置规则降级分析
- PDF：后端基于 `chromedp` 调用 Headless Chrome 渲染 A4 PDF

## 1. 项目结构

```text
SmartResume/
├─ frontend/                 # Vue2 前端应用
├─ backend/                  # Go 后端服务
├─ docs/                     # 系统级说明文档
├─ init.sh                   # 初始化数据库与模板
├─ smartset.sh               # 启停脚本
└─ README.md                 # 项目总览
```

关键目录说明：
- `frontend/src/views`：页面级视图，包含登录、注册、工作台、简历编辑页。
- `frontend/src/api`：前端接口层，对 `/api` 请求做统一封装。
- `backend/internal/handlers`：HTTP Handler，负责请求参数校验、鉴权上下文读取和响应封装。
- `backend/internal/services`：领域服务层，负责简历规范化、AI 调用、HTML 渲染、PDF 导出、上传目录和模板导入。
- `backend/internal/models`：GORM 模型定义。
- `backend/storage/migrations`：数据库迁移 SQL。
- `backend/storage/templates`：简历模板种子数据。
- `backend/storage/uploads`：头像等上传资源目录。

## 2. 核心能力

- 用户注册、登录、重置密码
- 简历创建、更新、查询
- V2 模块化简历结构编辑
- 模板中心与默认模板选择
- 基于 iframe `srcdoc` 的实时预览
- 后端 HTML 渲染与 A4 PDF 导出
- 用户头像上传与 `/uploads` 静态访问
- AI 简历分析、评分、建议生成与历史报告落库

## 3. 技术架构概览

```mermaid
flowchart LR
    U["用户浏览器"] --> F["Frontend<br/>Vue2 SPA"]
    F -->|HTTP /api| B["Backend<br/>Gin API"]
    B --> D["MySQL 8.0"]
    B --> S["本地存储<br/>uploads/templates"]
    B --> C["Headless Chrome<br/>chromedp"]
    B --> A["火山方舟 Ark Runtime<br/>豆包模型"]
```

补充说明：
- 前端只负责交互、状态管理和下载触发，不承担最终 PDF 生成。
- 后端是业务核心，统一负责鉴权、数据规范化、模板渲染、AI 调用和 PDF 生成。
- AI 分析失败时，后端会回退到本地规则分析，保证功能可用性。

## 4. 运行方式

### 4.1 初始化

首次运行前，执行数据库迁移和模板导入：

```bash
DB_USER=many DB_PASS=Welcome12 ./init.sh
```

### 4.2 启动后端

```bash
cd backend
cp .env.example .env
go run ./cmd
```

### 4.3 启动前端

```bash
cd frontend
npm install
npm run serve
```

### 4.4 使用脚本统一管理

```bash
./smartset.sh start
./smartset.sh status
./smartset.sh logs
./smartset.sh stop
```

## 5. 环境与依赖

基础要求：
- MySQL 8.0
- Go：以后端 `go.mod` 为准
- Node.js：建议与 Vue CLI 5 兼容版本
- Chrome / Edge / Chromium：供后端 PDF 导出使用

后端关键环境变量：
- `APP_ENV`：运行环境，`dev` 或生产环境
- `APP_HOST` / `APP_PORT`：服务监听地址
- `MYSQL_DSN`：MySQL 连接串
- `JWT_SECRET`：JWT 签名密钥
- `PUBLIC_BASE_URL`：预览和导出时生成资源绝对地址
- `ARK_API_KEY`：火山方舟 API Key
- `ARK_MODEL`：主模型或 Endpoint ID
- `ARK_MODEL_FALLBACKS`：模型回退列表
- `PDF_CHROME_PATH`：Chrome 可执行文件路径

## 6. 文档导航

- 项目系统架构：[docs/system-architecture.md](docs/system-architecture.md)
- 后端说明：[backend/README.md](backend/README.md)
- 前端说明：[frontend/README.md](frontend/README.md)
- AI 分析说明：[docs/ai-analyze.md](docs/ai-analyze.md)
- 后端 API 契约：`backend/docs/api.md`
- 后端数据库结构：`backend/docs/schema.md`
- 后端运维操作：`backend/docs/operations.md`

## 7. 开发约定

- API 统一前缀：`/api`
- 业务响应统一格式：

```json
{ "code": 0, "message": "ok", "data": {} }
```

- 需要登录的接口统一使用 `Authorization: Bearer <token>`
- 简历内容使用 V2 Schema，后端保存前统一做规范化和 HTML 清洗
- PDF 导出依赖后端浏览器环境与中文字体安装

## 8. 重点实现说明

### 8.1 预览与导出

- 实时预览：前端将当前编辑内容提交到 `POST /api/resumes/preview`，后端直接返回 HTML。
- 正式预览：前端请求 `GET /api/resumes/:id/preview`，适合查看已保存简历。
- PDF 导出：前端请求 `GET /api/resumes/:id/export`，后端渲染 HTML 并使用 Chrome 打印成 PDF。

### 8.2 AI 分析

- 分析入口：`POST /api/ai/analyze`
- 输入来源：优先取数据库内已保存简历；也支持直接传入内容
- 输出内容：摘要、综合评分、维度评分、修改建议、建议严重级别、AI 报告 ID
- 失败兜底：若模型不可用或返回异常，后端回退为本地规则分析

### 8.3 文件资源

- 头像上传接口返回 `/uploads/...` 形式路径
- 后端通过 `r.Static("/uploads", ...)` 暴露静态访问
- 导出时会尽量把本地头像内联成 Data URL，降低 PDF 渲染阶段的网络依赖

## 9. 建议阅读顺序

1. 先看 [docs/system-architecture.md](docs/system-architecture.md)，理解全局结构。
2. 再看 [backend/README.md](backend/README.md)，了解接口、服务、数据库和 AI/PDF 链路。
3. 最后看 [frontend/README.md](frontend/README.md)，理解页面、交互和前端状态流。
