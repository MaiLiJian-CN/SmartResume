# AI 简历分析实现说明

本文档聚焦 SmartResume 中的 AI 简历分析能力，对接口、数据结构、提示词设计、调用策略、降级逻辑和前端展示方式做专项说明。

## 1. 功能目标

AI 分析能力用于帮助用户快速发现简历问题，而不是直接替用户生成整份简历。当前目标包括：
- 对简历整体质量做摘要性判断
- 对简历打分并给出分维度评分
- 输出结构化建议，便于前端面板直接渲染
- 将分析结果落库，供后续追踪和审计

## 2. 接口定义

接口：

```http
POST /api/ai/analyze
Authorization: Bearer <token>
Content-Type: application/json
```

请求体支持两种模式：

### 2.1 基于已保存简历分析

```json
{
  "resume_id": 123,
  "max_suggestions": 6
}
```

### 2.2 基于临时内容分析

```json
{
  "content": {
    "schema_version": 2,
    "basic": {},
    "modules": []
  },
  "max_suggestions": 6
}
```

字段说明：
- `resume_id`：优先推荐，后端会从数据库取简历内容
- `content`：适合草稿分析或未保存内容
- `max_suggestions`：建议数量上限，后端会做范围限制

## 3. 返回结构

当前后端返回两种结果：

### 3.1 AI 结构化成功解析

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "summary": "整体结构完整，但成果量化不足。",
    "overall_score": 78,
    "score_breakdown": [
      {
        "key": "quantified_impact",
        "label": "成果量化",
        "score": 65,
        "comment": "经历描述中量化结果偏少"
      }
    ],
    "suggestions": [
      {
        "path": "modules[2].items[0].detail_html",
        "issue": "缺少量化成果",
        "suggestion": "补充数据指标，例如效率提升比例或项目规模。",
        "severity": "medium"
      }
    ],
    "advice": "优先补齐量化成果和岗位匹配关键词。",
    "ai_report_id": 42
  }
}
```

### 3.2 模型输出未能结构化解析

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "analysis": "原始模型输出文本",
    "ai_report_id": 42
  }
}
```

前端已兼容这两种模式，并优先展示结构化结果。

## 4. 后端实现架构

代码入口：
- `backend/internal/handlers/ai.go`
- `backend/internal/services/ai_client.go`

处理流程：

```mermaid
flowchart TD
    A["接收请求"] --> B["校验 JWT 与参数"]
    B --> C{"有 content ?"}
    C -- 是 --> D["使用传入内容"]
    C -- 否 --> E["按 resume_id 查询数据库"]
    E --> D
    D --> F["AnalyzeContent"]
    F --> G{"Ark 调用成功?"}
    G -- 是 --> H["解析结构化 JSON"]
    G -- 否 --> I["规则降级分析"]
    H --> J["写入 ai_reports"]
    I --> J
    J --> K["返回 summary / score / suggestions"]
```

## 5. 模型接入方式

当前采用火山方舟 Ark Runtime，支持豆包类模型。

后端会按以下顺序解析配置：
- `ARK_API_KEY`
- `AI_API_KEY`
- `VOLCENGINE_API_KEY`
- `API_KEY`

模型名解析支持：
- `ARK_MODEL`
- `AI_MODEL`
- `ARK_ENDPOINT_ID`
- `AI_ENDPOINT_ID`
- 回退列表如 `ARK_MODEL_FALLBACKS`

这意味着项目可以兼容多种部署习惯，不要求运维环境严格使用同一组变量名。

## 6. 提示词与输出结构设计

当前提示词设计原则：
- 强约束 JSON 输出
- 固定字段名，降低前端解析复杂度
- 使用中文描述问题和建议
- 限制建议数量和字段长度
- 要求评分有区分度，避免统一高分

输出结构核心字段：
- `summary`
- `overall_score`
- `score_breakdown`
- `suggestions`
- `advice`

其中 `suggestions[].path` 采用 JSONPath 风格字段路径，用于未来支持字段级回写。

## 7. 规则降级分析

当出现以下情况时，后端自动退回本地规则分析：
- 没有配置可用 API Key
- 没有可用模型
- 模型调用失败
- 超时
- 返回内容不是合法 JSON，且无法提取出 JSON 主体

规则分析当前覆盖：
- 姓名缺失
- 手机缺失
- 邮箱缺失
- 技能模块缺失
- 文本模块为空
- 经历项为空
- 经历缺少量化结果

降级结果与 AI 正常结果共享同一响应结构，这一点非常关键：
- 前端展示逻辑无需区分“真 AI”还是“本地规则”
- 用户始终能获得反馈

## 8. 前端展示方式

前端主要实现在：
- `frontend/src/views/ResumeEditor.vue`

交互流程：

```mermaid
sequenceDiagram
    participant U as 用户
    participant FE as ResumeEditor
    participant BE as /api/ai/analyze

    U->>FE: 点击 AI 分析
    FE->>FE: 先静默保存简历
    FE->>BE: POST analyze
    BE-->>FE: AI 结果
    FE->>FE: 渲染 Drawer
    FE-->>U: 显示评分、摘要、建议列表
```

前端展示内容：
- 分析中加载状态
- 已等待秒数
- 综合评分面板
- 分维度评分卡片
- 摘要卡片
- 总体建议卡片
- 建议列表
- 原始文本兜底展示

## 9. 数据落库设计

数据库表：
- `ai_reports`

当前字段：
- `id`
- `resume_id`
- `user_id`
- `analysis`
- `created_at`

当前实现里保存的是原始分析文本 `analysis`。如果后续需要：
- 审计结构化字段
- 做 AI 历史回放
- 做建议采纳统计

建议扩展：
- `raw_text`
- `analysis_json`
- `provider`
- `model`
- `status`

## 10. 稳定性设计

当前 AI 模块已实现以下保护：
- 模型超时控制
- HTTP Client 超时控制
- 代理异常绕过
- 多模型依次回退
- 本地规则兜底
- 解析失败时尝试截取 JSON 子串

这些机制共同保证：
- 不是所有错误都会直接暴露为“AI 功能不可用”
- 用户大多数情况下仍能得到可读建议

## 11. 当前局限

- 建议结果已结构化，但前端尚未做“定位字段并一键采纳”
- AI 提示词尚未结合具体岗位 JD 做定制化匹配分析
- AI 历史记录目前只保存原始文本，结构化复用能力有限
- 没有用户级频控和调用配额治理

## 12. 后续建议

1. 增加基于目标岗位 JD 的匹配度分析。
2. 为建议项增加“定位字段”和“采纳到表单”的前端回写机制。
3. 将结构化分析 JSON 单独持久化，便于统计与回溯。
4. 为 AI 接口增加频控、重试策略和监控指标。
