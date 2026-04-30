# SmartResume Frontend

本目录是 SmartResume 的前端单页应用，负责用户交互、表单编辑、状态维护、实时预览展示、AI 结果可视化和文件下载触发。

## 1. 技术栈

- UI 框架：`Vue 2`
- 路由：`Vue Router 3`
- 状态管理：`Vuex 3`
- 组件库：`Element UI`
- HTTP 客户端：`Axios`
- 工程化：`Vue CLI 5`

当前导出主链路说明：
- PDF 最终由后端生成
- 前端只负责调用导出接口并下载 `blob`
- `html2canvas`、`jspdf` 已存在于依赖中，但不是当前主链路导出方案

## 2. 前端架构

```mermaid
flowchart TD
    A["main.js"] --> B["App.vue"]
    B --> C["Vue Router"]
    B --> D["Vuex Store"]
    C --> E["Views"]
    E --> F["Dashboard"]
    E --> G["ResumeEditor"]
    E --> H["Login/Register/ResetPassword"]
    G --> I["RichTextEditor"]
    E --> J["API Layer"]
    J --> K["Axios Instance"]
    K --> L["/api Backend"]
```

前端分层职责：
- `views`：页面视图，承载业务交互和页面级状态。
- `components`：可复用组件，当前重点是富文本编辑器。
- `api`：接口封装层，统一调用后端接口。
- `router`：路由定义和登录态拦截。
- `store`：全局状态，目前主要管理 token。

## 3. 目录结构

```text
frontend/
├─ public/                    # 静态资源入口
├─ src/
│  ├─ api/                    # 接口封装
│  ├─ components/             # 通用组件
│  ├─ router/                 # 路由
│  ├─ store/                  # Vuex
│  ├─ styles/                 # 全局样式
│  ├─ views/                  # 页面级组件
│  ├─ App.vue
│  └─ main.js
├─ vue.config.js              # 开发代理配置
└─ package.json
```

## 4. 运行与开发

```bash
npm install
npm run serve
```

开发环境默认代理：
- `/api` -> `http://localhost:8080`
- `/uploads` -> `http://localhost:8080`

配置文件位置：
- `vue.config.js`

## 5. 页面与业务模块

### 5.1 登录与注册

页面：
- `src/views/Login.vue`
- `src/views/Register.vue`
- `src/views/ResetPassword.vue`

相关接口：
- `POST /api/auth/login`
- `POST /api/auth/register`
- `POST /api/auth/reset_password`

功能说明：
- 登录后 token 写入 Vuex 和 `localStorage`
- 路由守卫根据 token 控制访问权限
- 已登录用户访问登录/注册/重置页时会重定向到工作台

### 5.2 工作台 Dashboard

页面：
- `src/views/Dashboard.vue`

功能说明：
- 展示模板中心
- 展示用户已有简历列表
- 保存默认模板 ID 到 `localStorage`
- 从 token 中解析用户邮箱，用于顶部用户信息展示

相关接口：
- `GET /api/resumes`
- `GET /api/templates`

### 5.3 简历编辑器

页面：
- `src/views/ResumeEditor.vue`

组件：
- `src/components/RichTextEditor.vue`

能力说明：
- 基础信息编辑
- 模块增删改查
- 模块显示/隐藏
- 模块排序
- 列表型模块和文本型模块混合编辑
- 富文本录入
- 右侧实时预览
- AI 分析侧边抽屉
- 一键导出 PDF

### 5.4 API 封装

文件位置：
- `src/api/http.js`
- `src/api/auth.js`
- `src/api/resume.js`
- `src/api/templates.js`
- `src/api/upload.js`
- `src/api/reviews.js`

设计方式：
- 通过 Axios 实例统一设置 `baseURL=/api`
- 请求拦截器自动注入 `Authorization: Bearer <token>`
- 业务页面只调用封装函数，不直接散落原始请求代码

## 6. 状态管理与路由控制

### 6.1 Vuex

当前全局状态比较轻量，主要包括：
- `token`

实现特点：
- 登录后同步写入 `localStorage`
- 退出登录时同时清理本地缓存

### 6.2 Router

路由文件：
- `src/router/index.js`

关键规则：
- `/dashboard` 与 `/resume/:id?` 需要登录
- 未登录访问受保护页面会跳转 `/login`
- 已登录访问登录相关页面会跳回 `/dashboard`

## 7. 前后端通信架构

```mermaid
sequenceDiagram
    participant U as User
    participant FE as Vue Frontend
    participant API as Axios /api
    participant BE as Gin Backend

    U->>FE: 页面操作
    FE->>API: 发起业务请求
    API->>API: 注入 Bearer Token
    API->>BE: HTTP JSON / Blob
    BE-->>API: 统一响应结构
    API-->>FE: data / file / error
    FE-->>U: 表单更新、预览、下载、提示消息
```

通信特点：
- JSON 接口统一使用 `{ code, message, data }`
- 预览返回 HTML 字符串，由 `iframe srcdoc` 渲染
- 导出返回 `blob`，前端使用 `URL.createObjectURL` 下载

## 8. 简历编辑器技术架构

```mermaid
flowchart LR
    A["编辑表单"] --> B["content(schema v2)"]
    B --> C["scheduleLivePreview()"]
    C --> D["POST /api/resumes/preview"]
    D --> E["后端 HTML 渲染"]
    E --> F["iframe srcdoc 实时预览"]

    B --> G["save()"]
    G --> H["POST/PUT /api/resumes"]

    H --> I["analyze()"]
    I --> J["POST /api/ai/analyze"]
    J --> K["AI 结果抽屉"]

    H --> L["exportPdf()"]
    L --> M["GET /api/resumes/:id/export"]
    M --> N["blob 下载 PDF"]
```

说明：
- 前端内部维护 `content` 作为标准简历对象。
- 实时预览使用未保存内容直连后端渲染接口。
- AI 分析前会先静默保存，确保分析基于持久化内容。
- PDF 导出要求简历已保存，否则无 `resume_id` 无法导出。

## 9. AI 分析前端实现

代码位置：
- `src/views/ResumeEditor.vue`

关键行为：
- 点击“AI 分析”时先调用 `save({ silent: true })`
- 然后调用 `POST /api/ai/analyze`
- 分析结果放入 `analysisData`
- 使用 Drawer 展示：
  - 摘要
  - 综合评分
  - 分维度评分
  - 建议列表
  - 原始分析文本兜底展示

当前前端 AI 数据结构：

```js
{
  summary: '',
  suggestions: [],
  ai_report_id: 0,
  raw: '',
  advice: '',
  overall_score: null,
  score_breakdown: []
}
```

UI 特征：
- 分析期间显示计时器和加载状态
- 支持建议数量徽标
- 建议按严重级别打标签显示

## 10. 预览与导出实现

### 10.1 实时预览

使用链路：
- 前端编辑内容变化
- 调用 `previewResumeByContent`
- 后端返回 HTML
- 前端通过 `iframe :srcdoc="livePreviewHtml"` 渲染

优点：
- 预览结果与服务端导出链路一致
- 避免前端和后端分别维护两套简历渲染模板

### 10.2 导出 PDF

使用链路：
- 点击导出
- 调用 `exportResumePdf(id)`
- 接收 `blob`
- 构造临时下载链接并触发下载

注意：
- 当前前端不负责拼装 PDF 页面
- 导出质量由后端 HTML 模板和浏览器打印引擎决定

## 11. 上传与静态资源处理

头像上传流程：
1. 选择图片
2. 前端调用 `uploadAvatar`
3. 后端返回 `/uploads/...` URL
4. 前端写回 `content.basic.avatar_url`
5. 预览和导出时由后端处理该资源路径

兼容逻辑：
- 支持 `data:`、绝对 URL、`/uploads/...`、`uploads/...`
- 前端通过 `resolveAssetUrl` 做统一处理

## 12. 当前架构优点

- 前端业务接口集中，页面代码不需要关心底层请求细节
- 路由守卫和 token 管理简单直接，维护成本低
- 实时预览与正式导出统一依赖后端渲染结果，减少双端不一致
- AI 建议面板与编辑器同页协作，交互路径短

## 13. 当前限制与后续建议

- Vuex 全局状态较轻，未来若增加个人资料、模板设置、点评等模块，可考虑拆分 module
- AI 建议目前以展示为主，尚未提供字段级“采纳回写”
- Dashboard 已接入模板与简历列表，但“点评”能力目前主要停留在 API 层
- 依赖中的 `html2canvas` / `jspdf` 若长期不用，后续可评估是否清理

## 14. 相关接口

- 认证：`src/api/auth.js`
- 简历：`src/api/resume.js`
- 模板：`src/api/templates.js`
- 上传：`src/api/upload.js`
- 点评：`src/api/reviews.js`
