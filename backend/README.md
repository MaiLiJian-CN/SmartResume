# SmartResume Backend

本目录是 SmartResume 的后端服务，负责鉴权、简历数据管理、模板管理、头像上传、AI 分析、HTML 预览和 PDF 导出。后端是整个项目的业务中心。

## 1. 技术栈

- Web 框架：`Gin`
- ORM：`GORM`
- 数据库：`MySQL 8.0`
- 鉴权：`JWT`
- 密码加密：`bcrypt`
- HTML 安全清洗：`bluemonday`
- PDF 渲染：`chromedp + Headless Chrome`
- AI 接入：`Volcengine Ark Runtime SDK`

## 2. 架构分层

```mermaid
flowchart TD
    A["Router<br/>internal/router"] --> B["Handlers<br/>internal/handlers"]
    B --> C["Services<br/>internal/services"]
    C --> D["Models<br/>internal/models"]
    C --> E["MySQL"]
    C --> F["火山方舟 Ark Runtime"]
    C --> G["Headless Chrome"]
    C --> H["storage/uploads"]
    C --> I["storage/templates"]
```

分层职责：
- `router`：注册路由、中间件和静态资源目录。
- `handlers`：处理 HTTP 请求、参数校验、用户上下文、返回结构。
- `services`：封装业务能力，避免 Handler 直接堆积逻辑。
- `models`：定义数据库模型和 ORM 映射。
- `storage`：落地 SQL、模板种子、上传文件等持久化资源。

## 3. 目录结构

```text
backend/
├─ cmd/
│  ├─ main.go                    # 服务入口
│  ├─ seed_templates/            # 模板种子导入工具
│  └─ migrate_resumes_v2/        # 旧版简历迁移工具
├─ config/
│  └─ config.go                  # 环境配置加载
├─ internal/
│  ├─ handlers/                  # HTTP Handler
│  ├─ middleware/                # JWT 鉴权中间件
│  ├─ models/                    # GORM 模型
│  ├─ router/                    # 路由装配
│  └─ services/                  # 业务服务层
├─ storage/
│  ├─ migrations/                # 数据库迁移 SQL
│  ├─ templates/                 # 模板种子
│  └─ uploads/                   # 上传资源
└─ docs/                         # API / Schema / 运维文档
```

## 4. 启动流程

后端启动主流程位于 `cmd/main.go`：

1. 加载配置 `config.Load()`
2. 校验非开发环境下的 `JWT_SECRET`
3. 初始化数据库连接池 `services.InitDB`
4. 自动确保模板存在 `services.EnsureTemplates`
5. 注入全局配置到 Handler `handlers.Init`
6. 构造 Gin Router 并启动 HTTP 服务

## 5. 运行配置

建议先复制环境变量模板：

```bash
cp .env.example .env
go run ./cmd
```

关键环境变量：
- `APP_ENV`：运行环境
- `APP_HOST` / `APP_PORT`：监听地址
- `MYSQL_DSN`：数据库 DSN
- `JWT_SECRET`：JWT 签名密钥
- `PUBLIC_BASE_URL`：预览/导出时资源绝对地址
- `ARK_API_KEY`：火山方舟密钥
- `ARK_MODEL`：主模型或 Endpoint ID
- `ARK_MODEL_FALLBACKS`：AI 模型回退列表
- `ARK_BASE_URL`：Ark 网关地址
- `ARK_TIMEOUT_SECONDS`：AI 调用超时
- `PDF_CHROME_PATH`：指定浏览器路径
- `PDF_CHROME_TIMEOUT_SECONDS`：PDF 导出超时
- `PDF_CHROME_CONCURRENCY`：PDF 渲染并发上限

## 6. 核心业务模块

### 6.1 认证与用户安全

代码位置：
- `internal/handlers/auth.go`
- `internal/middleware/jwt.go`
- `internal/services/auth.go`
- `internal/services/validation.go`

实现内容：
- 注册：邮箱格式校验、密码加密、创建用户、签发 JWT
- 登录：邮箱校验、密码比对、失败次数统计
- 防爆破：3 分钟窗口累计 5 次失败则锁定 5 分钟
- 重置密码：通过昵称 + 邮箱做身份匹配

### 6.2 简历数据管理

代码位置：
- `internal/handlers/resume.go`
- `internal/services/resume_schema_v2.go`

实现内容：
- 简历创建、查询、更新
- 统一规范为 V2 Schema
- 保存前清洗富文本内容，避免存储型 XSS
- 返回前兜底升级旧数据为 V2 格式

当前 V2 简历结构要点：
- `basic`：姓名、性别、年龄、经验、联系方式、头像等
- `modules[]`：模块化简历主体
- `settings`：模板 ID、页面缩放等附加设置

### 6.3 模板体系

代码位置：
- `internal/handlers/templates.go`
- `internal/services/resume_template.go`
- `internal/services/template_seed.go`
- `storage/templates/*.json`

实现内容：
- 模板元信息和默认简历 JSON 由数据库维护
- 首次启动自动导入模板
- 支持通过 `cmd/seed_templates` 按模板 ID 做 upsert

### 6.4 预览与 PDF 导出

代码位置：
- `internal/handlers/export.go`
- `internal/services/resume_render.go`
- `internal/services/pdf.go`
- `internal/services/html_sanitize.go`

链路说明：
1. Handler 获取简历内容或前端传入内容
2. 统一规范到 V2
3. 计算 `baseURL`，处理 `/uploads` 等资源访问地址
4. `RenderResumeHTML` 生成完整 HTML
5. `RenderPDFWithChrome` 调用 Headless Chrome 输出 A4 PDF

实现特性：
- `POST /api/resumes/preview` 支持未保存内容的即时预览
- `GET /api/resumes/:id/preview` 支持已保存简历预览
- `GET /api/resumes/:id/export` 返回 PDF 二进制流
- 导出时对本地头像尽量内联为 Data URL，降低资源加载失败概率
- 通过并发令牌控制浏览器导出压力

### 6.5 文件上传

代码位置：
- `internal/handlers/upload.go`
- `internal/services/uploads.go`

实现内容：
- 支持头像上传
- 仅允许图片类型
- 根据 `scope=profile|resume` 分类存储
- 统一落在 `storage/uploads/user/<user_id>/...`

### 6.6 AI 简历分析

代码位置：
- `internal/handlers/ai.go`
- `internal/services/ai_client.go`
- `internal/models/models.go` 中的 `AiReport`

功能说明：
- 从数据库读取已保存简历，或接收前端直接传入内容
- 调用火山方舟大模型生成结构化分析结果
- 输出摘要、评分、分维度说明和建议列表
- 将原始分析结果持久化到 `ai_reports`

## 7. AI 实现架构

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant H as AI Handler
    participant S as AnalyzeContent
    participant Ark as Ark Runtime
    participant DB as MySQL

    FE->>H: POST /api/ai/analyze
    H->>H: 校验 JWT / resume_id / content
    H->>DB: 查询简历（可选）
    H->>S: AnalyzeContent(content, maxSuggestions)
    S->>S: 解析 API Key / Model / BaseURL / Timeout
    S->>Ark: Chat Completion
    Ark-->>S: JSON 分析结果
    S-->>H: raw + parsed result
    H->>DB: 保存 ai_reports
    H-->>FE: summary / score / suggestions / ai_report_id
```

当前 AI 模块设计特点：
- 支持多组环境变量别名，兼容不同部署方式。
- 支持主模型 + 回退模型列表。
- 支持代理绕过和自定义超时。
- 模型失败时自动回退为本地规则分析，不让接口彻底不可用。

规则降级分析可检查的问题包括：
- 基础信息缺失
- 联系方式缺失
- 技能模块缺失
- 经历描述为空
- 经历内容缺少量化成果

## 8. 数据库模型

核心表：
- `users`：用户与登录风控字段
- `resumes`：简历主体，`content` 使用 JSON
- `resume_templates`：模板元信息与模板内容
- `ai_reports`：AI 分析历史
- `reviews`：用户点评

数据库关系图：

```mermaid
erDiagram
    USERS ||--o{ RESUMES : owns
    USERS ||--o{ AI_REPORTS : creates
    USERS ||--o{ REVIEWS : writes
    RESUMES ||--o{ AI_REPORTS : generates

    USERS {
        bigint id PK
        varchar email
        varchar nickname
        varchar password_hash
    }

    RESUMES {
        bigint id PK
        bigint user_id FK
        varchar title
        tinyint schema_version
        varchar template_id
        json content
    }

    AI_REPORTS {
        bigint id PK
        bigint resume_id FK
        bigint user_id FK
        mediumtext analysis
    }

    RESUME_TEMPLATES {
        varchar id PK
        varchar name
        varchar description
        varchar thumbnail
        json content
    }

    REVIEWS {
        bigint id PK
        bigint user_id FK
        text content
    }
```

## 9. API 分组

### 9.1 公共接口

- `GET /healthz`
- `GET /api/healthz`
- `GET /api/templates`
- `POST /api/auth/register`
- `POST /api/auth/login`
- `POST /api/auth/reset_password`

### 9.2 鉴权接口

- `GET /api/resumes`
- `POST /api/resumes`
- `POST /api/resumes/preview`
- `GET /api/resumes/:id`
- `PUT /api/resumes/:id`
- `GET /api/resumes/:id/preview`
- `GET /api/resumes/:id/export`
- `POST /api/ai/analyze`
- `POST /api/upload/avatar`
- `GET /api/reviews`
- `POST /api/reviews`

## 10. 关键约束与风险点

### 10.1 `PUBLIC_BASE_URL`

如果部署在反向代理或跨域环境中，没有正确设置 `PUBLIC_BASE_URL`，预览和导出里的头像资源可能错误指向 `localhost` 或错误主机。

### 10.2 PDF 导出依赖浏览器和字体

后端导出依赖系统中可用的 Chrome / Edge / Chromium，以及中文字体。若系统缺少 CJK 字体，导出 PDF 可能出现中文方框。

Ubuntu 可安装：

```bash
sudo apt update
sudo apt install -y fonts-noto-cjk fonts-noto-cjk-extra
sudo fc-cache -fv
```

### 10.3 AI 能力与稳定性

AI 分析依赖外部模型服务，实际稳定性受以下因素影响：
- API Key 是否配置正确
- 模型或 Endpoint 是否可用
- 网络代理是否干扰 Ark 请求
- 返回 JSON 是否符合约定

当前代码已通过回退模型、请求超时和规则降级降低风险。

## 11. 后续演进建议

- 将模板渲染从单一 HTML 模板升级为 renderer registry
- 为 AI 建议增加字段级“采纳/回写”能力
- 为导出增加任务队列与结果缓存，降低高并发 PDF 压力
- 将当前基于邮箱和昵称的重置密码升级为验证码或邮件令牌机制

## 12. 相关文档

- `docs/api.md`
- `docs/schema.md`
- `docs/operations.md`
