# SmartResume 系统架构说明

本文档面向开发、维护和二次扩展，系统性说明 SmartResume 项目的前端、后端、数据库、AI 大模型和 PDF 导出链路，以及它们在当前项目中的协作方式。

## 1. 文档目标

本文档回答四类核心问题：
- 项目由哪些子系统组成，各自职责是什么
- 前后端如何通信，数据如何流动
- AI 大模型在本项目中是如何接入和降级的
- 数据库存储什么，和业务功能如何对应

## 2. 系统总体架构

```mermaid
flowchart TB
    User["用户"] --> Browser["浏览器"]
    Browser --> Frontend["前端 SPA<br/>Vue2 + Element UI"]
    Frontend -->|/api JSON / Blob| Backend["后端 API<br/>Gin + GORM"]
    Backend --> DB["MySQL 8.0"]
    Backend --> Uploads["本地文件存储<br/>storage/uploads"]
    Backend --> Templates["模板种子 / 模板表"]
    Backend --> AI["火山方舟 Ark Runtime"]
    Backend --> PDF["Headless Chrome<br/>chromedp"]
```

系统定位：
- 前端负责用户交互和状态驱动。
- 后端负责业务收敛与统一输出。
- 数据库负责持久化用户、简历、模板、AI 报告和点评。
- AI 模型负责给出结构化简历分析。
- 浏览器打印引擎负责生成最终 PDF。

## 3. 功能架构图

```mermaid
mindmap
  root((SmartResume))
    用户与安全
      注册
      登录
      重置密码
      JWT 鉴权
      登录失败锁定
    简历编辑
      基础信息
      模块化结构
      富文本编辑
      模块排序
      模块显隐
    模板体系
      模板列表
      默认模板
      模板种子导入
    预览与导出
      实时 HTML 预览
      已保存预览
      PDF 导出
      头像资源处理
    AI 能力
      简历评分
      问题识别
      修改建议
      AI 报告落库
      规则降级分析
    资源与运维
      头像上传
      数据库迁移
      启停脚本
      模板导入工具
```

## 4. 前后端通信架构图

```mermaid
flowchart LR
    FE["Frontend Views"] --> API["Axios API Layer"]
    API --> AUTH["Authorization Header"]
    AUTH --> BE["Gin Router"]
    BE --> H["Handlers"]
    H --> S["Services"]
    S --> DB["MySQL"]
    S --> AI["Ark Runtime"]
    S --> PDF["Chrome PDF"]
    S --> FS["Uploads / Templates"]
```

通信协议与响应约定：
- 协议：HTTP / HTTPS
- 数据格式：JSON
- 文件导出：PDF 二进制 `blob`
- 统一响应格式：

```json
{ "code": 0, "message": "ok", "data": {} }
```

重要约束：
- HTTP 状态码不一定表达完整业务结果，前端必须先看 `code`
- 登录后请求统一携带 `Authorization: Bearer <token>`

## 5. 业务主链路说明

### 5.1 登录链路

```mermaid
sequenceDiagram
    participant U as 用户
    participant FE as Frontend
    participant BE as Backend
    participant DB as MySQL

    U->>FE: 输入邮箱和密码
    FE->>BE: POST /api/auth/login
    BE->>DB: 查询用户
    BE->>BE: 校验密码 / 风控计数
    BE-->>FE: token + user
    FE->>FE: token 写入 Vuex 和 localStorage
```

### 5.2 简历编辑与实时预览链路

```mermaid
sequenceDiagram
    participant FE as ResumeEditor
    participant BE as Backend
    participant R as RenderResumeHTML

    FE->>FE: 用户修改表单
    FE->>BE: POST /api/resumes/preview
    BE->>BE: NormalizeResumeContentToV2
    BE->>R: 渲染 HTML
    R-->>BE: HTML
    BE-->>FE: {html}
    FE->>FE: iframe srcdoc 实时展示
```

### 5.3 导出 PDF 链路

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant BE as Export Handler
    participant Render as HTML Renderer
    participant Chrome as Headless Chrome

    FE->>BE: GET /api/resumes/:id/export
    BE->>BE: 查询简历 + 鉴权
    BE->>Render: 生成 HTML
    Render-->>BE: 完整 HTML
    BE->>Chrome: PrintToPDF
    Chrome-->>BE: PDF bytes
    BE-->>FE: application/pdf
    FE->>FE: blob 下载
```

## 6. 数据库架构

### 6.1 核心表说明

- `users`
  - 保存用户身份信息、密码哈希和登录风控字段
- `resumes`
  - 保存用户简历主数据
  - `content` 使用 JSON 保存 V2 简历结构
- `resume_templates`
  - 保存模板定义、缩略图和模板默认内容
- `ai_reports`
  - 保存 AI 分析结果原文
- `reviews`
  - 保存用户点评内容

### 6.2 数据关系图

```mermaid
erDiagram
    USERS ||--o{ RESUMES : "1:N"
    USERS ||--o{ REVIEWS : "1:N"
    USERS ||--o{ AI_REPORTS : "1:N"
    RESUMES ||--o{ AI_REPORTS : "1:N"
```

### 6.3 为什么简历使用 JSON 存储

原因：
- 简历模块化结构变化频繁，关系型拆表成本高
- 模板差异主要体现在内容结构与默认模块，不适合强约束多表模型
- AI 分析、预览渲染、模板切换都更适合直接消费完整 JSON

当前收益：
- 模块扩展成本低
- 模板演进更灵活
- 前后端都能围绕同一份 `content` 工作

## 7. AI 大模型实现架构

### 7.1 目标

AI 功能的目标不是替代用户写简历，而是做结构化辅助分析，帮助用户快速发现问题并获得可执行的优化建议。

当前输出重点：
- 简历摘要
- 综合评分
- 分维度评分
- 具体问题列表
- 改写建议
- 严重级别

### 7.2 AI 功能图

```mermaid
flowchart TD
    A["简历 JSON"] --> B["后端规范化"]
    B --> C["构造系统提示词 + 用户提示词"]
    C --> D["Ark Runtime / 豆包模型"]
    D --> E["结构化 JSON 结果"]
    E --> F["后端解析"]
    F --> G["写入 ai_reports"]
    F --> H["返回前端评分与建议"]
    D -.失败/超时.-> I["规则降级分析"]
    I --> G
    I --> H
```

### 7.3 AI 调用策略

`backend/internal/services/ai_client.go` 实现了以下策略：
- 多环境变量兼容读取 Key、模型名和 BaseURL
- 支持主模型与回退模型列表
- 支持超时与代理控制
- 要求模型尽量输出固定 JSON
- 解析失败时尝试提取响应中的 JSON 子串
- 模型不可用时使用本地规则分析兜底

### 7.4 AI 提示词设计思路

当前提示词要求模型：
- 只输出 JSON
- 使用中文总结
- 给出 `overall_score` 和 `score_breakdown`
- 按 `path / issue / suggestion / severity` 输出建议
- 严格限制建议数量

这意味着前端可以用统一的数据结构渲染，而不是依赖自然语言长文本。

### 7.5 AI 降级策略分析

降级规则用于处理以下情况：
- `ARK_API_KEY` 未配置
- 模型不可访问
- 网络超时
- 返回结构异常

降级分析规则会检查：
- 是否缺少姓名、电话、邮箱
- 是否没有技能模块
- 是否存在空模块或空经历
- 是否缺少量化结果

该设计的价值在于：
- 用户始终能拿到“某种形式的分析结果”
- 前端无需区分 AI 成功和 AI 降级的展示层结构
- 生产环境更稳定，避免“功能完全不可用”

## 8. 前端实现架构

### 8.1 页面分工

- `Login.vue`：登录
- `Register.vue`：注册
- `ResetPassword.vue`：重置密码
- `Dashboard.vue`：模板中心、简历列表、默认模板选择
- `ResumeEditor.vue`：简历编辑、实时预览、导出、AI 分析

### 8.2 前端状态设计

前端状态分两类：
- 全局状态：`token`
- 页面状态：表单内容、预览 HTML、AI 分析结果、弹窗和抽屉状态

这种设计适合当前项目规模，简单直接，避免过度工程化。

### 8.3 为什么实时预览交给后端

原因：
- PDF 导出本身就是后端渲染
- 若前端另写一套预览模板，容易和导出结果不一致
- 同一个 HTML 模板既服务预览，也服务 PDF 打印，维护成本更低

## 9. 非功能性设计

### 9.1 安全

- JWT 鉴权保护简历、AI、上传、点评接口
- 富文本内容清洗，降低 XSS 风险
- 登录失败次数统计与临时锁定

### 9.2 稳定性

- PDF 导出增加超时与并发控制
- AI 调用增加超时、模型回退与规则降级
- 预览与导出共用渲染逻辑，减少偏差

### 9.3 可维护性

- 前后端结构清晰，职责基本分离
- 文档已拆分为根项目、前端、后端、系统架构四层
- 模板、数据库迁移、启动脚本均可独立维护

## 10. 当前架构的优势与局限

### 10.1 优势

- 业务主链路完整，用户从写简历到导出闭环清晰
- AI、预览、导出都由后端统一收敛，保证结果一致性
- 简历结构采用 JSON，适合持续演进
- 规则降级使 AI 功能具备较强容错性

### 10.2 局限

- 简历模板当前仍偏单一 HTML renderer，模板扩展深度有限
- AI 建议已生成但尚未形成字段级自动采纳工作流
- PDF 导出依赖本机浏览器环境，部署环境差异会影响稳定性
- 点评功能已有接口，但前端业务入口尚不突出

## 11. 建议的后续演进方向

1. 抽象模板渲染注册中心，按 `template_id` 分发不同 renderer。
2. 为 AI 建议补充字段定位和采纳回写机制。
3. 为导出增加异步任务和结果缓存，降低高并发问题。
4. 将用户重置密码升级为验证码或邮箱令牌流程。
5. 增加统一的系统配置文档和部署清单，进一步标准化生产环境。
