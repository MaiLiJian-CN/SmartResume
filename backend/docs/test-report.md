# SmartResume 接口测试报告

日期：2026-02-06

## 一、测试环境
- 前端：Vue2 开发服务器 `npm run serve`（Vue CLI 默认端口，或按实际输出为准）
- 后端：Go 服务 `go run ./cmd`，地址 `http://127.0.0.1:8080`
- 数据库：MySQL（数据库名 `smart_resume`）
- 测试账号：临时注册账号（每次测试新建）

## 二、测试范围与结论
- 前端访问：通过
- 后端健康检查：通过
- 前端代理转发到后端：通过
- 登录/鉴权：通过
- 简历创建/列表/更新/获取：通过
- 简历预览（HTML）：通过
- 简历导出（PDF）：通过（中文需安装字体）
- 路径不一致：`/api/healthz` 返回 404（后端仅有 `/healthz`，不在 `/api` 下）
- 跨域：未发现问题（使用 devServer 代理）

## 三、接口测试明细

### 1. 健康检查（后端直连）
- 接口：`GET /healthz`
- 完整地址：`http://127.0.0.1:8080/healthz`
- 请求参数：无
- 正例返回：
  - HTTP 200
  - Body：`{"ok":true}`
- 反例：无
- 结果：通过

### 2. 健康检查（前端代理）
- 接口：`GET /api/healthz`
- 说明：后端路由为 `/healthz`，不在 `/api` 前缀下
- 结果：`/api/healthz` 返回 404 属于预期

### 3. 登录（前端代理）
- 接口：`POST /api/auth/login`
- 完整地址：`http://127.0.0.1:5173/api/auth/login`
- 请求头：`Content-Type: application/json`
- 请求参数（Body）：
  - `email`：string
  - `password`：string
- 正例请求：
  - `{"email":"test@example.com","password":"Passw0rd!"}`
- 正例返回：
  - HTTP 200
  - `code`: 0
  - `data.token`: string（JWT）
  - `data.user`: 用户信息
- 反例请求：
  - 缺失 `email` 或 `password`
- 反例返回：
  - HTTP 400
  - `code` 非 0（错误信息）
- 结果：通过

### 4. 简历列表（后端直连）
- 接口：`GET /api/resumes`
- 完整地址：`http://127.0.0.1:8080/api/resumes`
- 请求头：`Authorization: Bearer <token>`
- 请求参数：无
- 正例返回：
  - HTTP 200
  - `code`: 0
  - `data.items`: 数组
- 反例请求：
  - 不带 `Authorization`
- 反例返回：
  - HTTP 401
- 结果：通过

### 5. 简历创建（后端直连）
- 接口：`POST /api/resumes`
- 完整地址：`http://127.0.0.1:8080/api/resumes`
- 请求头：
  - `Content-Type: application/json`
  - `Authorization: Bearer <token>`
- 请求参数（Body）：
  - `title`：string
  - `content`：object（JSON）
- 正例请求：
  - `{"title":"Test Resume","content":{"schema_version":2,"basic":{"name":"Test"},"modules":[],"settings":{"template_id":"classic"}}}`
- 正例返回：
  - HTTP 200
  - `code`: 0
  - `data.item`: 创建结果
- 反例请求：
  - `title` 为空或 `content` 为空
- 反例返回：
  - HTTP 400
- 结果：通过

### 6. 简历创建（前端代理）
- 接口：`POST /api/resumes`
- 完整地址：`http://127.0.0.1:5173/api/resumes`
- 请求头：
  - `Content-Type: application/json`
  - `Authorization: Bearer <token>`
- 请求参数（Body）：
  - `title`：string
  - `content`：object（JSON）
- 正例请求：
  - `{"title":"Proxy Resume","content":{"name":"Proxy","skills":["Go","Vue"]}}`
- 正例返回：
  - HTTP 200
  - `code`: 0
  - `data.item`: 创建结果
- 反例请求：
  - 不带 `Authorization`
- 反例返回：
  - HTTP 401
- 结果：通过

### 7. 简历列表（前端代理）
- 接口：`GET /api/resumes`
- 完整地址：`http://127.0.0.1:5173/api/resumes`
- 请求头：`Authorization: Bearer <token>`
- 请求参数：无
- 正例返回：
  - HTTP 200
  - `code`: 0
  - `data.items`: 数组
- 反例请求：
  - 不带 `Authorization`
- 反例返回：
  - HTTP 401
- 结果：通过

## 四、问题与建议
- 路径不一致：前端代理访问 `/api/healthz` 返回 404。
  - 建议：后端新增 `/api/healthz` 路由，或前端改为请求 `/healthz`。

- PDF 中文方框：
  - 原因：服务器缺少中文字体
  - 解决：安装 `fonts-noto-cjk` 并刷新字体缓存（见 `README.md`）

## 五、备注
- 所有请求均通过 `curl` 验证
- 使用 devServer 代理后，浏览器未出现 CORS 报错
