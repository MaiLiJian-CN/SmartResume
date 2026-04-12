# AI 润色接口与实现方案（/api/ai/analyze）

更新时间：2026-03-04

## 1. 目标与原则

- 目标：用户在简历编辑页完成保存后，触发 AI 润色，得到结构化修改建议作为参考。
- 原则：
  - 先保存，再分析（以数据库版本为准，避免分析未保存草稿）。
  - 返回结构化建议，前端可定位字段并提供“采纳”操作。
  - 兼容失败场景（AI 超时、返回非 JSON、权限不匹配）。

## 2. 接口定义

## 2.1 Endpoint

- `POST /api/ai/analyze`
- Auth：`Authorization: Bearer <token>` 必填
- Content-Type：`application/json`

## 2.2 请求体

推荐请求（保存后分析）：

```json
{
  "resume_id": 123,
  "context": "editor",
  "max_suggestions": 10
}
```

兼容请求（仅草稿分析，可选）：

```json
{
  "content": { "schema_version": 2, "basic": {}, "modules": [] },
  "context": "editor",
  "max_suggestions": 10
}
```

字段约束：

- `resume_id`：优先使用；提供时必须校验归属当前用户。
- `content`：仅当 `resume_id` 不传时使用；建议大小 <= 200KB。
- `context`：可选，默认 `editor`。
- `max_suggestions`：可选，默认 10，建议上限 50。

## 2.3 成功响应

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "summary": "整体结构完整，但项目经历缺少量化结果。",
    "suggestions": [
      {
        "id": "s1",
        "path": "modules[2].items[0].detail_html",
        "issue": "缺少量化结果",
        "suggestion": "补充量化成果，例如“将接口响应延迟降低 35%”。",
        "severity": "medium"
      }
    ],
    "raw_text": "（可选）模型原始输出",
    "ai_report_id": 42
  }
}
```

字段说明：

- `summary`：一句话总结。
- `suggestions[]`：结构化建议列表。
- `path`：JSONPath-like 字段路径，用于前端定位和采纳。
- `severity`：`low | medium | high`。
- `ai_report_id`：分析记录 ID，便于历史查看和审计。

## 2.4 错误响应示例

```json
{ "code": 400, "message": "invalid payload" }
{ "code": 401, "message": "unauthorized" }
{ "code": 403, "message": "forbidden resume access" }
{ "code": 429, "message": "too many requests" }
{ "code": 500, "message": "ai provider error" }
{ "code": 504, "message": "ai timeout" }
```

## 3. 前端实现方式（ResumeEditor）

## 3.1 交互流程（推荐）

1. 用户点击“保存”后，获得/确认 `resume_id`。
2. 显示“AI 润色建议”按钮（或“保存并润色”组合按钮）。
3. 点击后调用 `POST /api/ai/analyze`，请求体仅发送 `resume_id`（推荐）。
4. 展示 `summary` + `suggestions` 列表。
5. 每条建议支持：
  - “定位”：滚动并聚焦对应字段。
  - “采纳”：将 `suggestion` 写入 `path` 对应字段（谨慎覆盖，建议二次确认）。

## 3.2 前端数据结构建议

```js
aiResult: {
  summary: '',
  suggestions: [],
  ai_report_id: 0,
  raw_text: ''
}
```

建议项：

```js
{
  id: 's1',
  path: 'modules[2].items[0].detail_html',
  issue: '缺少量化结果',
  suggestion: '补充量化成果...',
  severity: 'medium'
}
```

## 3.3 采纳逻辑建议

- 对 `path` 做白名单解析，仅允许可编辑字段：
  - `basic.*`
  - `modules[i].title`
  - `modules[i].content_html`
  - `modules[i].items[j].detail_html`
  - `modules[i].items[j].time/org/role`
- 对富文本字段，默认“追加建议”优于“整段覆盖”。
- 采纳后提示用户再次保存（将 AI 采纳结果持久化）。

## 3.4 UI 建议（最小可行）

- 在编辑页右侧增加“AI 建议面板”。
- 按严重级别显示颜色标识。
- 提供按钮：`定位`、`采纳`、`全部忽略`。
- 分析中显示 loading，防重复点击。

## 4. 后端实现方式（Gin + GORM）

## 4.1 Handler 流程

1. 解析请求体，校验 `resume_id/content` 至少有一个。
2. 若有 `resume_id`：
  - 查询 `resumes`，校验归属当前用户。
  - 使用 DB 中的 `content` 作为分析输入。
3. 规范化内容到 V2（调用现有 `NormalizeResumeContentToV2`）。
4. 构造 prompt 调用 AI provider（超时建议 8-12 秒）。
5. 解析 AI 输出为结构化 JSON：
  - 若返回非 JSON，走容错解析或降级为单条建议。
6. 持久化到 `ai_reports`（`analysis` + `raw_text`）。
7. 返回标准响应（含 `ai_report_id`）。

## 4.2 请求与返回结构（Go 建议）

```go
type AnalyzeReq struct {
    ResumeID       uint64          `json:"resume_id"`
    Content        json.RawMessage `json:"content"`
    Context        string          `json:"context"`
    MaxSuggestions int             `json:"max_suggestions"`
}

type Suggestion struct {
    ID         string `json:"id"`
    Path       string `json:"path"`
    Issue      string `json:"issue"`
    Suggestion string `json:"suggestion"`
    Severity   string `json:"severity"` // low|medium|high
}

type AnalyzeData struct {
    Summary     string       `json:"summary"`
    Suggestions []Suggestion `json:"suggestions"`
    RawText     string       `json:"raw_text,omitempty"`
    AIReportID  uint64       `json:"ai_report_id"`
}
```

## 4.3 存储建议（ai_reports）

建议字段：

- `id` BIGINT UNSIGNED PK
- `resume_id` BIGINT UNSIGNED NULL
- `user_id` BIGINT UNSIGNED NOT NULL
- `analysis` MEDIUMTEXT（存结构化 JSON）
- `raw_text` MEDIUMTEXT（可选）
- `created_at` DATETIME(3)

说明：

- 若当前表还没有 `raw_text` 字段，需要补 migration。
- `analysis` 建议存 JSON 字符串，方便审计与回放。

## 4.4 稳定性与安全

- 限流：建议按用户限流（如 5 次/分钟）。
- 超时：调用 provider 设置超时，超时返回 `504`。
- 隐私：调用第三方模型前去敏或最小化传输字段。
- 日志：避免打印完整简历正文，记录 `resume_id`、`ai_report_id`、错误码即可。

## 5. 与当前代码的对齐修改清单

当前项目存在的差异：

- 现状后端仅返回 `analysis` 字符串。
- 现状前端仅展示纯文本，不支持建议列表和采纳。

应修改为：

1. 后端 `POST /api/ai/analyze` 返回 `summary + suggestions + ai_report_id`。
2. 前端编辑页将“AI 分析”升级为“AI 润色建议”面板。
3. 前端触发时机改为“保存后再分析”（或“保存并润色”）。
4. `docs/api.md` 同步更新 AI 响应结构，避免文档冲突。

## 6. cURL 示例

```bash
curl -X POST http://localhost:8080/api/ai/analyze \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"resume_id":123,"context":"editor","max_suggestions":10}'
```
