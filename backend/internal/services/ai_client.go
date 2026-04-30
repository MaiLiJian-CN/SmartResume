package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
)

type Suggestion struct {
	ID         string `json:"id"`
	Path       string `json:"path"`
	Issue      string `json:"issue"`
	Suggestion string `json:"suggestion"`
	Severity   string `json:"severity"`
}

type ScoreDimension struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	Score   int    `json:"score"`
	Comment string `json:"comment,omitempty"`
}

type ModuleQuestion struct {
	ID          string `json:"id"`
	ModuleID    string `json:"module_id"`
	ModuleTitle string `json:"module_title,omitempty"`
	Question    string `json:"question"`
	Reason      string `json:"reason,omitempty"`
	Placeholder string `json:"placeholder,omitempty"`
}

type AnalyzeResult struct {
	Summary         string           `json:"summary"`
	OverallScore    int              `json:"overall_score,omitempty"`
	ScoreBreakdown  []ScoreDimension `json:"score_breakdown,omitempty"`
	Suggestions     []Suggestion     `json:"suggestions"`
	Advice          string           `json:"advice,omitempty"`
	ModuleQuestions []ModuleQuestion `json:"module_questions,omitempty"`
}

type RewriteAnswer struct {
	QuestionID string `json:"question_id,omitempty"`
	ModuleID   string `json:"module_id"`
	Answer     string `json:"answer"`
}

type ModuleUpdate struct {
	ModuleID    string         `json:"module_id"`
	ContentHTML string         `json:"content_html,omitempty"`
	Items       []ResumeItemV2 `json:"items,omitempty"`
}

type ChangedModule struct {
	ModuleID    string `json:"module_id"`
	ModuleTitle string `json:"module_title"`
}

type RewriteResult struct {
	Summary       string         `json:"summary"`
	ModuleUpdates []ModuleUpdate `json:"module_updates"`
}

func loadDotEnvKey(path string, keys ...string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(b), "\n")
	kv := make(map[string]string, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(parts[0])
		v := strings.TrimSpace(parts[1])
		v = strings.Trim(v, "\"'")
		kv[k] = v
	}
	for _, k := range keys {
		if v := strings.TrimSpace(kv[k]); v != "" {
			return v
		}
	}
	return ""
}

func resolveArkAPIKey() string {
	if v := strings.TrimSpace(os.Getenv("ARK_API_KEY")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("AI_API_KEY")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("VOLCENGINE_API_KEY")); v != "" {
		return v
	}
	if v := strings.TrimSpace(os.Getenv("API_KEY")); v != "" {
		return v
	}
	for _, p := range []string{".env", "backend/.env"} {
		if v := loadDotEnvKey(p, "ARK_API_KEY", "AI_API_KEY", "VOLCENGINE_API_KEY", "API_KEY"); v != "" {
			return v
		}
	}
	return ""
}

func resolveArkModels() []string {
	var models []string
	seen := map[string]struct{}{}
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		models = append(models, v)
	}
	addCSV := func(v string) {
		for _, item := range strings.Split(v, ",") {
			add(item)
		}
	}

	add(os.Getenv("ARK_MODEL"))
	add(os.Getenv("AI_MODEL"))
	add(os.Getenv("ARK_ENDPOINT_ID"))
	add(os.Getenv("AI_ENDPOINT_ID"))
	add(os.Getenv("VOLCENGINE_MODEL"))
	add(os.Getenv("MODEL"))
	addCSV(os.Getenv("ARK_MODEL_FALLBACKS"))
	addCSV(os.Getenv("AI_MODEL_FALLBACKS"))
	addCSV(os.Getenv("ARK_ENDPOINT_FALLBACKS"))
	addCSV(os.Getenv("AI_ENDPOINT_FALLBACKS"))
	addCSV(os.Getenv("VOLCENGINE_MODEL_FALLBACKS"))
	addCSV(os.Getenv("MODEL_FALLBACKS"))

	for _, p := range []string{".env", "backend/.env"} {
		add(loadDotEnvKey(p, "ARK_MODEL", "AI_MODEL", "ARK_ENDPOINT_ID", "AI_ENDPOINT_ID", "VOLCENGINE_MODEL", "MODEL"))
		addCSV(loadDotEnvKey(p, "ARK_MODEL_FALLBACKS", "AI_MODEL_FALLBACKS", "ARK_ENDPOINT_FALLBACKS", "AI_ENDPOINT_FALLBACKS", "VOLCENGINE_MODEL_FALLBACKS", "MODEL_FALLBACKS"))
	}

	// Only use built-in defaults when caller provided no explicit model candidates.
	if len(models) == 0 {
		add("doubao-seed-1-8-251228")
		add("doubao-1-5-pro-32k-250115")
		add("doubao-1-5-lite-32k-250115")
		add("doubao-pro-32k")
		add("doubao-lite-32k")
	}

	return models
}

func resolveArkBaseURL() string {
	defaultBaseURL := "https://ark.cn-beijing.volces.com/api/v3"
	candidates := []string{
		strings.TrimSpace(os.Getenv("ARK_BASE_URL")),
		strings.TrimSpace(os.Getenv("AI_BASE_URL")),
		strings.TrimSpace(os.Getenv("VOLCENGINE_BASE_URL")),
		strings.TrimSpace(os.Getenv("BASE_URL")),
	}
	for _, c := range candidates {
		if c != "" {
			return strings.TrimRight(c, "/")
		}
	}
	for _, p := range []string{".env", "backend/.env"} {
		if v := loadDotEnvKey(p, "ARK_BASE_URL", "AI_BASE_URL", "VOLCENGINE_BASE_URL", "BASE_URL"); v != "" {
			return strings.TrimRight(v, "/")
		}
	}
	return defaultBaseURL
}

func resolveDisableProxy() bool {
	candidates := []string{
		strings.TrimSpace(os.Getenv("ARK_DISABLE_PROXY")),
		strings.TrimSpace(os.Getenv("AI_DISABLE_PROXY")),
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		v, err := strconv.ParseBool(c)
		if err == nil {
			return v
		}
	}
	for _, p := range []string{".env", "backend/.env"} {
		raw := loadDotEnvKey(p, "ARK_DISABLE_PROXY", "AI_DISABLE_PROXY")
		if raw == "" {
			continue
		}
		v, err := strconv.ParseBool(raw)
		if err == nil {
			return v
		}
	}
	return false
}

func shouldBypassProxy(proxyURL *url.URL) bool {
	if proxyURL == nil {
		return false
	}
	host := strings.ToLower(strings.TrimSpace(proxyURL.Hostname()))
	port := strings.TrimSpace(proxyURL.Port())
	return (host == "127.0.0.1" || host == "localhost") && port == "9"
}

func newArkHTTPClient(timeout time.Duration, disableProxy bool) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if disableProxy {
		transport.Proxy = nil
	} else {
		transport.Proxy = func(req *http.Request) (*url.URL, error) {
			proxyURL, err := http.ProxyFromEnvironment(req)
			if err != nil {
				return nil, err
			}
			if shouldBypassProxy(proxyURL) {
				log.Printf("AnalyzeContent: ignore invalid proxy %q for Ark request", proxyURL.String())
				return nil, nil
			}
			return proxyURL, nil
		}
	}

	transport.DialContext = (&net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}).DialContext
	transport.TLSHandshakeTimeout = 15 * time.Second
	transport.ResponseHeaderTimeout = 45 * time.Second
	transport.ExpectContinueTimeout = 1 * time.Second

	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
	}
}

func resolveAITimeout() time.Duration {
	const defaultSeconds = 60
	candidates := []string{
		strings.TrimSpace(os.Getenv("ARK_TIMEOUT_SECONDS")),
		strings.TrimSpace(os.Getenv("AI_TIMEOUT_SECONDS")),
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		sec, err := strconv.Atoi(c)
		if err != nil || sec <= 0 {
			continue
		}
		if sec < 10 {
			sec = 10
		}
		if sec > 180 {
			sec = 180
		}
		return time.Duration(sec) * time.Second
	}
	return defaultSeconds * time.Second
}

func minDuration(a, b time.Duration) time.Duration {
	if a < b {
		return a
	}
	return b
}

func isPermanentModelError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "ModelNotOpen") ||
		strings.Contains(s, "InvalidEndpointOrModel.NotFound") ||
		strings.Contains(s, "does not exist or you do not have access")
}

func buildAnalyzePrompts(content []byte, maxSuggestions, maxQuestions int) (string, string) {
	systemPrompt := fmt.Sprintf(`You are a senior resume reviewer and resume writer for Chinese job candidates.

You will receive a SmartResume schema-v2 JSON resume.

Phase 1 goals:
1. Score the current resume from a recruiter's perspective.
2. Provide the most important actionable suggestions.
3. Ask follow-up questions for resume modules so the next round can rewrite module content better.

Output rules:
- Return ONLY valid JSON.
- All natural-language fields must be Simplified Chinese.
- Focus follow-up questions on modules, not basic personal profile.
- Ask at most %d suggestions and at most %d follow-up questions.
- Each follow-up question must point to an existing module_id from the input.

Return this JSON shape exactly:
{
  "summary": "string",
  "overall_score": 0,
  "score_breakdown": [
    {"key":"quantified_impact","label":"成果量化","score":0,"comment":"string"},
    {"key":"job_alignment","label":"岗位匹配","score":0,"comment":"string"},
    {"key":"clarity","label":"表达质量","score":0,"comment":"string"},
    {"key":"completeness","label":"结构完整","score":0,"comment":"string"},
    {"key":"skills_strength","label":"技能竞争力","score":0,"comment":"string"}
  ],
  "suggestions": [
    {"id":"s1","path":"modules[0].items[0].detail_html","issue":"string","suggestion":"string","severity":"low|medium|high"}
  ],
  "advice": "string",
  "module_questions": [
    {
      "id":"q1",
      "module_id":"projects",
      "module_title":"项目经历",
      "question":"string",
      "reason":"string",
      "placeholder":"string"
    }
  ]
}

Scoring rules:
- Use 0-100 integer scores.
- Deduct points for placeholder content, weak quantified impact, poor job alignment, empty modules, vague wording, and duplicated information.
- Avoid inflated scoring.

Question rules:
- Every question must be module-specific and evidence-based.
- Include at least one concrete anchor from current module content in each question (for example: current role, project name, period, missing metric, or missing responsibility).
- Make questions answerable in 1-4 sentences.
- Avoid generic filler such as "Do you want to add anything else?".`, maxSuggestions, maxQuestions)

	userPrompt := fmt.Sprintf("Resume JSON:\n%s\n\nReview this resume and return the required JSON.", strings.TrimSpace(string(content)))
	return systemPrompt, userPrompt
}

func buildRewritePrompts(content []byte, answers []RewriteAnswer) (string, string, error) {
	answerBytes, err := json.Marshal(answers)
	if err != nil {
		return "", "", err
	}

	systemPrompt := `You are a senior Chinese resume writer.

You will receive:
1. The original SmartResume schema-v2 JSON resume.
2. The user's answers to follow-up questions.

Phase 2 goal:
- Rewrite ONLY the module contents.
- Do NOT modify or infer any basic personal information.
- Do NOT change module id, type, title, enabled, or order.
- Return only module updates that can be merged back into the original resume.

Strict writing rules:
- All natural-language fields must be Simplified Chinese.
- Keep facts truthful. Do not fabricate schools, companies, dates, grades, metrics, tools, awards, or results.
- If the user's answers clarify facts, integrate them.
- If a fact is missing, improve wording but do not invent a new fact.
- Prefer concise recruiter-friendly phrasing and quantified impact when supported.
- Use only safe HTML tags: p, ul, ol, li, strong, em, br.
- For text modules, return content_html.
- For list modules, return rewritten items with time, org, role, and detail_html.

Return ONLY valid JSON in this shape:
{
  "summary": "string",
  "module_updates": [
    {"module_id":"projects","items":[{"time":"string","org":"string","role":"string","detail_html":"<ul><li>...</li></ul>"}]},
    {"module_id":"self_evaluation","content_html":"<ul><li>...</li></ul>"}
  ]
}`

	userPrompt := fmt.Sprintf("Original resume JSON:\n%s\n\nUser answers JSON:\n%s\n\nGenerate module-only rewrite updates.", strings.TrimSpace(string(content)), string(answerBytes))
	return systemPrompt, userPrompt, nil
}

var (
	questionNumberHintRe  = regexp.MustCompile(`\d+|%|kpi|KPI|提升|增长|下降|缩短|节省`)
	questionPlaceholderRe = regexp.MustCompile(`(?i)\bxx\b|待补充|示例|模板|可根据`)
	questionHTMLTagRe     = regexp.MustCompile(`<[^>]+>`)
)

type moduleQuestionCandidate struct {
	Q        ModuleQuestion
	Priority int
}

func plainTextFromHTML(s string) string {
	s = questionHTMLTagRe.ReplaceAllString(s, "")
	s = strings.ReplaceAll(s, "&nbsp;", " ")
	s = strings.TrimSpace(s)
	return s
}

func shortSnippet(s string, limit int) string {
	rs := []rune(strings.TrimSpace(s))
	if len(rs) <= limit {
		return string(rs)
	}
	return string(rs[:limit]) + "..."
}

func buildListModuleQuestion(m ResumeModuleV2) (ModuleQuestion, int) {
	if len(m.Items) == 0 {
		return ModuleQuestion{
			ModuleID:    m.ID,
			ModuleTitle: m.Title,
			Question:    fmt.Sprintf("你希望在“%s”模块里重点展示哪 1-2 段经历？请给出每段经历的时间、组织、角色，以及最有说服力的成果。", m.Title),
			Reason:      "该模块暂无可用于改写的经历条目。",
			Placeholder: "例如：2025/01-2025/03，XX公司，后端开发；负责xx，结果是xx。",
		}, 8
	}

	bestIdx := 0
	bestScore := -1
	bestReasons := []string{}
	for i, it := range m.Items {
		reasons := make([]string, 0, 6)
		score := 0
		detailPlain := plainTextFromHTML(it.DetailHTML)
		if strings.TrimSpace(it.Time) == "" {
			reasons = append(reasons, "缺少时间")
			score += 2
		}
		if strings.TrimSpace(it.Org) == "" {
			reasons = append(reasons, "缺少组织信息")
			score += 2
		}
		if strings.TrimSpace(it.Role) == "" {
			reasons = append(reasons, "缺少角色")
			score += 2
		}
		if detailPlain == "" {
			reasons = append(reasons, "缺少职责和结果描述")
			score += 4
		} else {
			if questionPlaceholderRe.MatchString(detailPlain) {
				reasons = append(reasons, "存在模板化占位内容")
				score += 3
			}
			if len([]rune(detailPlain)) < 28 {
				reasons = append(reasons, "描述过短")
				score += 2
			}
			if !questionNumberHintRe.MatchString(detailPlain) {
				reasons = append(reasons, "缺少量化结果")
				score += 2
			}
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
			bestReasons = reasons
		}
	}

	target := m.Items[bestIdx]
	anchorParts := make([]string, 0, 3)
	if strings.TrimSpace(target.Org) != "" {
		anchorParts = append(anchorParts, target.Org)
	}
	if strings.TrimSpace(target.Role) != "" {
		anchorParts = append(anchorParts, target.Role)
	}
	if strings.TrimSpace(target.Time) != "" {
		anchorParts = append(anchorParts, target.Time)
	}
	anchor := "第 " + fmt.Sprintf("%d", bestIdx+1) + " 条经历"
	if len(anchorParts) > 0 {
		anchor = strings.Join(anchorParts, " / ")
	}
	detailPlain := plainTextFromHTML(target.DetailHTML)
	if detailPlain == "" {
		detailPlain = "暂无描述"
	}

	question := fmt.Sprintf("在“%s”模块里，针对“%s”，请补充你具体负责的任务、采用的方法/工具、以及可以量化的结果（数字、比例、时长或规模）。", m.Title, anchor)
	reason := "当前问题：" + strings.Join(bestReasons, "、")
	placeholder := "例如：负责xxx，使用xxx工具，最终把xxx指标从A提升到B。"
	if bestScore <= 0 {
		question = fmt.Sprintf("在“%s”模块里，哪一段经历最能打动招聘方？请补充该经历的关键动作和结果。", m.Title)
		reason = "该模块可进一步强化亮点表达。"
		placeholder = "建议补充你亲自完成的关键动作和业务结果。"
	}
	if bestScore > 0 && detailPlain != "暂无描述" {
		placeholder = "当前描述：" + shortSnippet(detailPlain, 50)
	}

	return ModuleQuestion{
		ModuleID:    m.ID,
		ModuleTitle: m.Title,
		Question:    question,
		Reason:      reason,
		Placeholder: placeholder,
	}, bestScore
}

func buildTextModuleQuestion(m ResumeModuleV2) (ModuleQuestion, int) {
	contentPlain := plainTextFromHTML(m.ContentHTML)
	score := 0
	reasons := make([]string, 0, 4)
	if contentPlain == "" {
		score += 5
		reasons = append(reasons, "内容为空")
	} else {
		if questionPlaceholderRe.MatchString(contentPlain) {
			score += 3
			reasons = append(reasons, "存在模板化占位内容")
		}
		if len([]rune(contentPlain)) < 40 {
			score += 2
			reasons = append(reasons, "信息密度偏低")
		}
		if !questionNumberHintRe.MatchString(contentPlain) {
			score += 1
			reasons = append(reasons, "缺少可验证事实或量化信息")
		}
	}

	question := fmt.Sprintf("在“%s”模块中，请补充 3-4 条和目标岗位强相关的要点，每条最好包含场景或证据。", m.Title)
	reason := "该模块可进一步提升说服力。"
	placeholder := "例如：在xx场景中使用xx完成xx，结果是xx。"
	if len(reasons) > 0 {
		reason = "当前问题：" + strings.Join(reasons, "、")
	}
	if contentPlain != "" {
		question = fmt.Sprintf("你在“%s”里提到“%s”。请补充更具体的事实支撑（做了什么、如何做到、结果如何）。", m.Title, shortSnippet(contentPlain, 30))
	}

	return ModuleQuestion{
		ModuleID:    m.ID,
		ModuleTitle: m.Title,
		Question:    question,
		Reason:      reason,
		Placeholder: placeholder,
	}, score
}

func defaultModuleQuestions(content []byte, maxQuestions int) []ModuleQuestion {
	v2, err := ParseResumeContentV2(content)
	if err != nil {
		return nil
	}

	candidates := make([]moduleQuestionCandidate, 0, len(v2.Modules))
	for _, m := range v2.Modules {
		if !m.Enabled {
			continue
		}
		var q ModuleQuestion
		var score int
		if m.Type == "list" {
			q, score = buildListModuleQuestion(m)
		} else {
			q, score = buildTextModuleQuestion(m)
		}
		candidates = append(candidates, moduleQuestionCandidate{Q: q, Priority: score})
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Priority > candidates[j].Priority
	})

	limit := len(candidates)
	if maxQuestions > 0 && limit > maxQuestions {
		limit = maxQuestions
	}
	out := make([]ModuleQuestion, 0, limit)
	for i := 0; i < limit; i++ {
		q := candidates[i].Q
		q.ID = fmt.Sprintf("q%d", i+1)
		out = append(out, q)
	}
	return out
}

func normalizeAnalyzeResult(parsed *AnalyzeResult, content []byte, maxSuggestions, maxQuestions int) *AnalyzeResult {
	if parsed == nil {
		return nil
	}

	if parsed.Suggestions == nil {
		parsed.Suggestions = []Suggestion{}
	}
	if maxSuggestions > 0 && len(parsed.Suggestions) > maxSuggestions {
		parsed.Suggestions = parsed.Suggestions[:maxSuggestions]
	}

	v2, _ := ParseResumeContentV2(content)
	moduleMap := map[string]string{}
	for _, m := range v2.Modules {
		moduleMap[m.ID] = m.Title
	}

	filteredQuestions := make([]ModuleQuestion, 0, len(parsed.ModuleQuestions))
	seen := map[string]struct{}{}
	for _, q := range parsed.ModuleQuestions {
		moduleID := strings.TrimSpace(q.ModuleID)
		if moduleID == "" {
			continue
		}
		title, ok := moduleMap[moduleID]
		if !ok {
			continue
		}
		key := moduleID + "|" + strings.TrimSpace(q.Question)
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		if strings.TrimSpace(q.ID) == "" {
			q.ID = fmt.Sprintf("q%d", len(filteredQuestions)+1)
		}
		if strings.TrimSpace(q.ModuleTitle) == "" {
			q.ModuleTitle = title
		}
		filteredQuestions = append(filteredQuestions, q)
	}
	if len(filteredQuestions) == 0 {
		filteredQuestions = defaultModuleQuestions(content, maxQuestions)
	}
	if maxQuestions > 0 && len(filteredQuestions) > maxQuestions {
		filteredQuestions = filteredQuestions[:maxQuestions]
	}
	parsed.ModuleQuestions = filteredQuestions

	if strings.TrimSpace(parsed.Summary) == "" {
		parsed.Summary = "已完成第一轮分析，请先回答模块追问再生成新版简历内容。"
	}
	return parsed
}

func sanitizeRewriteAnswers(answers []RewriteAnswer) []RewriteAnswer {
	out := make([]RewriteAnswer, 0, len(answers))
	for _, ans := range answers {
		answer := strings.TrimSpace(ans.Answer)
		moduleID := strings.TrimSpace(ans.ModuleID)
		if moduleID == "" || answer == "" {
			continue
		}
		out = append(out, RewriteAnswer{
			QuestionID: strings.TrimSpace(ans.QuestionID),
			ModuleID:   moduleID,
			Answer:     answer,
		})
	}
	return out
}

func cloneTextStyle(in *ResumeTextStyle) *ResumeTextStyle {
	if in == nil {
		return defaultTextStyle()
	}
	out := *in
	return &out
}

func preferString(primary, fallback string) string {
	if strings.TrimSpace(primary) != "" {
		return strings.TrimSpace(primary)
	}
	return strings.TrimSpace(fallback)
}

func mergeModuleUpdates(original ResumeContentV2, updates []ModuleUpdate) (ResumeContentV2, []ChangedModule) {
	byID := make(map[string]ModuleUpdate, len(updates))
	for _, upd := range updates {
		moduleID := strings.TrimSpace(upd.ModuleID)
		if moduleID == "" {
			continue
		}
		byID[moduleID] = upd
	}

	changed := make([]ChangedModule, 0, len(byID))
	for i := range original.Modules {
		mod := &original.Modules[i]
		upd, ok := byID[mod.ID]
		if !ok {
			continue
		}

		moduleChanged := false
		switch mod.Type {
		case "text":
			nextHTML := strings.TrimSpace(upd.ContentHTML)
			if nextHTML != "" && nextHTML != strings.TrimSpace(mod.ContentHTML) {
				mod.ContentHTML = nextHTML
				moduleChanged = true
			}
		case "list":
			if len(upd.Items) == 0 {
				break
			}
			items := make([]ResumeItemV2, 0, len(upd.Items))
			for idx, item := range upd.Items {
				var old ResumeItemV2
				if idx < len(mod.Items) {
					old = mod.Items[idx]
				}
				items = append(items, ResumeItemV2{
					Time:        preferString(item.Time, old.Time),
					Org:         preferString(item.Org, old.Org),
					Role:        preferString(item.Role, old.Role),
					DetailHTML:  preferString(item.DetailHTML, old.DetailHTML),
					DetailStyle: cloneTextStyle(old.DetailStyle),
				})
			}
			if len(items) > 0 {
				mod.Items = items
				moduleChanged = true
			}
		}

		if moduleChanged {
			changed = append(changed, ChangedModule{ModuleID: mod.ID, ModuleTitle: mod.Title})
		}
	}

	original = sanitizeAndCanonicalizeV2(original)
	return original, changed
}

func htmlFromAnswer(answer, fallback string) string {
	answer = strings.TrimSpace(answer)
	if answer == "" {
		return fallback
	}
	lines := strings.FieldsFunc(answer, func(r rune) bool {
		return r == '\n' || r == '；' || r == ';'
	})
	items := make([]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(strings.TrimLeft(line, "-鈥?234567890.銆?"))
		if line == "" {
			continue
		}
		items = append(items, line)
	}
	if len(items) == 0 {
		return "<p>" + escapeText(answer) + "</p>"
	}
	var b strings.Builder
	b.WriteString("<ul>")
	for _, item := range items {
		b.WriteString("<li>")
		b.WriteString(escapeText(item))
		b.WriteString("</li>")
	}
	b.WriteString("</ul>")
	return b.String()
}

func fallbackAnalyzeByRules(content []byte, maxSuggestions, maxQuestions int, reason string) (string, *AnalyzeResult) {
	type basicInfo struct {
		Name  string `json:"name"`
		Phone string `json:"phone"`
		Email string `json:"email"`
	}
	type listItem struct {
		DetailHTML string `json:"detail_html"`
	}
	type moduleItem struct {
		ID          string     `json:"id"`
		Title       string     `json:"title"`
		Type        string     `json:"type"`
		ContentHTML string     `json:"content_html"`
		Items       []listItem `json:"items"`
	}
	type resumeV2 struct {
		Basic   basicInfo    `json:"basic"`
		Modules []moduleItem `json:"modules"`
	}

	summary := "AI 服务当前不可用，已返回本地规则分析和模块追问。"
	lowerReason := strings.ToLower(reason)
	if strings.Contains(lowerReason, "modelnotopen") || strings.Contains(lowerReason, "invalidendpointormodel.notfound") {
		summary = "AI 模型未开通或无权限访问，已临时返回本地规则分析和模块追问。"
	} else if strings.Contains(lowerReason, "deadline exceeded") {
		summary = "AI 模型请求超时，已临时返回本地规则分析和模块追问。"
	}
	res := AnalyzeResult{
		Summary:     summary,
		Suggestions: make([]Suggestion, 0, 6),
	}

	var doc resumeV2
	_ = json.Unmarshal(content, &doc)

	add := func(path, issue, suggestion, severity string) {
		if maxSuggestions > 0 && len(res.Suggestions) >= maxSuggestions {
			return
		}
		res.Suggestions = append(res.Suggestions, Suggestion{
			ID:         fmt.Sprintf("r%d", len(res.Suggestions)+1),
			Path:       path,
			Issue:      issue,
			Suggestion: suggestion,
			Severity:   severity,
		})
	}

	if strings.TrimSpace(doc.Basic.Name) == "" {
		add("basic.name", "缺少姓名", "请补充真实姓名。", "high")
	}
	if strings.TrimSpace(doc.Basic.Phone) == "" {
		add("basic.phone", "缺少电话", "请补充可联系手机号。", "high")
	}
	if strings.TrimSpace(doc.Basic.Email) == "" {
		add("basic.email", "缺少邮箱", "请补充正式邮箱地址。", "high")
	}

	hasSkills := false
	numberHint := regexp.MustCompile(`\d+|%|kpi|KPI|提升|增长|下降|缩短|节省`)
	for mi, m := range doc.Modules {
		lowerID := strings.ToLower(strings.TrimSpace(m.ID))
		lowerTitle := strings.ToLower(strings.TrimSpace(m.Title))
		if strings.Contains(lowerID, "skill") || strings.Contains(lowerTitle, "skill") || strings.Contains(m.Title, "技能") {
			hasSkills = true
		}

		if m.Type == "text" && strings.TrimSpace(m.ContentHTML) == "" {
			add(fmt.Sprintf("modules[%d].content_html", mi), "模块内容为空", "请补充与岗位直接相关的具体信息。", "medium")
		}
		if m.Type != "list" {
			continue
		}
		for ii, it := range m.Items {
			t := strings.TrimSpace(it.DetailHTML)
			if t == "" {
				add(fmt.Sprintf("modules[%d].items[%d].detail_html", mi, ii), "经历描述为空", "请写清职责、方法和结果。", "high")
				continue
			}
			if !numberHint.MatchString(t) {
				add(fmt.Sprintf("modules[%d].items[%d].detail_html", mi, ii), "缺少量化结果", "尽量补充比例、数量、效率或业务结果。", "medium")
			}
		}
	}

	if !hasSkills {
		add("modules", "缺少技能模块", "建议增加技能模块，并与目标岗位建立直接对应。", "medium")
	}

	res.ModuleQuestions = defaultModuleQuestions(content, maxQuestions)
	if len(res.Suggestions) == 0 {
		res.Summary = "简历结构基本完整，建议继续补充模块细节和量化成果。"
	}

	rawBytes, _ := json.Marshal(res)
	return string(rawBytes), &res
}

func requestAIWithModel(
	ctx context.Context,
	client *arkruntime.Client,
	modelName string,
	systemPrompt string,
	userPrompt string,
) (string, error) {
	const maxRetries = 3
	const retryDelay = 2 * time.Second
	const maxTokens = 1600

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(retryDelay * time.Duration(attempt))
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return "", ctx.Err()
			}
		}

		temperature := float32(0.2)
		responseJSON := model.ResponseFormat{Type: model.ResponseFormatJsonObject}
		req := model.CreateChatCompletionRequest{
			Model: modelName,
			Messages: []*model.ChatCompletionMessage{
				{Role: "system", Content: &model.ChatCompletionMessageContent{StringValue: volcengine.String(systemPrompt)}},
				{Role: "user", Content: &model.ChatCompletionMessageContent{StringValue: volcengine.String(userPrompt)}},
			},
			MaxTokens:      volcengine.Int(maxTokens),
			Temperature:    volcengine.Float32(temperature),
			ResponseFormat: &responseJSON,
			Stream:         volcengine.Bool(false),
		}

		resp, err := client.CreateChatCompletion(ctx, req)
		if err != nil {
			log.Printf("Attempt %d: Create completion error: model=%s err=%v", attempt+1, modelName, err)
			if isPermanentModelError(err) {
				return "", fmt.Errorf("create completion error: %w", err)
			}
			if attempt == maxRetries-1 {
				return "", fmt.Errorf("create completion error: %w", err)
			}
			continue
		}
		if len(resp.Choices) == 0 || resp.Choices[0] == nil || resp.Choices[0].Message.Content == nil {
			err = fmt.Errorf("empty choices in response")
			log.Printf("Attempt %d: model=%s empty response", attempt+1, modelName)
			if attempt == maxRetries-1 {
				return "", err
			}
			continue
		}

		content := strings.TrimSpace(volcengine.StringValue(resp.Choices[0].Message.Content.StringValue))
		if content == "" {
			err = fmt.Errorf("empty model content")
			log.Printf("Attempt %d: model=%s empty content", attempt+1, modelName)
			if attempt == maxRetries-1 {
				return "", err
			}
			continue
		}
		return content, nil
	}

	return "", fmt.Errorf("max retries reached")
}

func extractJSONObject(raw string) string {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start {
		return ""
	}
	return raw[start : end+1]
}

func AnalyzeContent(ctx context.Context, content []byte, maxSuggestions, maxQuestions int) (raw string, parsed *AnalyzeResult, err error) {
	apiKey := resolveArkAPIKey()
	models := resolveArkModels()
	baseURL := resolveArkBaseURL()

	log.Printf("AnalyzeContent: apiKey length=%d, models count=%d, baseURL=%s, models=%v", len(apiKey), len(models), baseURL, models)
	if apiKey == "" || len(models) == 0 {
		log.Printf("AnalyzeContent: no API key or models configured, using rule-based fallback")
		rawFallback, parsedFallback := fallbackAnalyzeByRules(content, maxSuggestions, maxQuestions, "missing ai config")
		return rawFallback, parsedFallback, nil
	}

	timeout := resolveAITimeout()
	disableProxy := resolveDisableProxy()

	httpClient := newArkHTTPClient(timeout, disableProxy)
	client := arkruntime.NewClientWithApiKey(
		apiKey,
		arkruntime.WithBaseUrl(baseURL),
		arkruntime.WithHTTPClient(httpClient),
	)
	systemPrompt, userPrompt := buildAnalyzePrompts(content, maxSuggestions, maxQuestions)

	var (
		rawOut    string
		lastErr   error
		usedModel string
	)
	deadline := time.Now().Add(timeout)
	for _, modelName := range models {
		modelName = strings.TrimSpace(modelName)
		if modelName == "" {
			continue
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			lastErr = context.DeadlineExceeded
			break
		}
		perModelTimeout := minDuration(remaining, 25*time.Second)
		log.Printf("AnalyzeContent: trying model=%s", modelName)
		ctxModel, cancelModel := context.WithTimeout(ctx, perModelTimeout)
		rawOut, lastErr = requestAIWithModel(ctxModel, client, modelName, systemPrompt, userPrompt)
		cancelModel()
		if lastErr == nil {
			usedModel = modelName
			break
		}
		log.Printf("AnalyzeContent: model=%s failed: %v", modelName, lastErr)
	}

	if lastErr != nil {
		log.Printf("AnalyzeContent: all models failed, falling back to rule-based analyzer")
		rawFallback, parsedFallback := fallbackAnalyzeByRules(content, maxSuggestions, maxQuestions, fmt.Sprintf("%v", lastErr))
		return rawFallback, parsedFallback, nil
	}

	log.Printf("AnalyzeContent: model=%s succeeded", usedModel)
	var parsedRes AnalyzeResult
	if err := json.Unmarshal([]byte(rawOut), &parsedRes); err != nil {
		log.Printf("AnalyzeContent: JSON parsing failed: %v", err)
		if sub := extractJSONObject(rawOut); sub != "" && json.Unmarshal([]byte(sub), &parsedRes) == nil {
			log.Printf("AnalyzeContent: best effort extraction succeeded")
			return rawOut, normalizeAnalyzeResult(&parsedRes, content, maxSuggestions, maxQuestions), nil
		}
		log.Printf("AnalyzeContent: best effort extraction failed, using fallback structured result")
		_, parsedFallback := fallbackAnalyzeByRules(content, maxSuggestions, maxQuestions, "invalid model json")
		return rawOut, parsedFallback, nil
	}

	return rawOut, normalizeAnalyzeResult(&parsedRes, content, maxSuggestions, maxQuestions), nil
}

func fallbackRewriteResumeContent(content []byte, answers []RewriteAnswer) (string, ResumeContentV2, []ChangedModule, error) {
	v2, err := ParseResumeContentV2(content)
	if err != nil {
		return "", ResumeContentV2{}, nil, err
	}

	grouped := map[string][]string{}
	for _, ans := range sanitizeRewriteAnswers(answers) {
		grouped[ans.ModuleID] = append(grouped[ans.ModuleID], ans.Answer)
	}

	updates := make([]ModuleUpdate, 0, len(grouped))
	for _, mod := range v2.Modules {
		moduleAnswers := grouped[mod.ID]
		if len(moduleAnswers) == 0 {
			continue
		}

		joined := strings.Join(moduleAnswers, "\n")
		if mod.Type == "text" {
			updates = append(updates, ModuleUpdate{
				ModuleID:    mod.ID,
				ContentHTML: htmlFromAnswer(joined, mod.ContentHTML),
			})
			continue
		}

		items := make([]ResumeItemV2, 0, len(mod.Items))
		for idx, item := range mod.Items {
			next := item
			if idx == 0 {
				next.DetailHTML = htmlFromAnswer(joined, item.DetailHTML)
			}
			items = append(items, next)
		}
		if len(items) == 0 {
			items = append(items, ResumeItemV2{DetailHTML: htmlFromAnswer(joined, "")})
		}
		updates = append(updates, ModuleUpdate{
			ModuleID: mod.ID,
			Items:    items,
		})
	}

	rewritten, changed := mergeModuleUpdates(v2, updates)
	rawBytes, _ := json.Marshal(RewriteResult{
		Summary:       "AI 服务当前不可用，已根据你的补充信息生成一版本地模块草稿。",
		ModuleUpdates: updates,
	})
	return string(rawBytes), rewritten, changed, nil
}

func RewriteResumeContent(ctx context.Context, content []byte, answers []RewriteAnswer) (string, ResumeContentV2, []ChangedModule, string, error) {
	sanitizedAnswers := sanitizeRewriteAnswers(answers)
	if len(sanitizedAnswers) == 0 {
		return "", ResumeContentV2{}, nil, "", fmt.Errorf("at least one non-empty answer is required")
	}

	apiKey := resolveArkAPIKey()
	models := resolveArkModels()
	baseURL := resolveArkBaseURL()
	if apiKey == "" || len(models) == 0 {
		rawFallback, revisedFallback, changedFallback, err := fallbackRewriteResumeContent(content, sanitizedAnswers)
		return rawFallback, revisedFallback, changedFallback, "已根据你的补充信息生成一版新的模块内容，基础信息保持不变。", err
	}

	timeout := resolveAITimeout()
	disableProxy := resolveDisableProxy()

	httpClient := newArkHTTPClient(timeout, disableProxy)
	client := arkruntime.NewClientWithApiKey(
		apiKey,
		arkruntime.WithBaseUrl(baseURL),
		arkruntime.WithHTTPClient(httpClient),
	)
	systemPrompt, userPrompt, err := buildRewritePrompts(content, sanitizedAnswers)
	if err != nil {
		return "", ResumeContentV2{}, nil, "", err
	}

	var (
		rawOut    string
		lastErr   error
		usedModel string
	)
	deadline := time.Now().Add(timeout)
	for _, modelName := range models {
		modelName = strings.TrimSpace(modelName)
		if modelName == "" {
			continue
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			lastErr = context.DeadlineExceeded
			break
		}
		perModelTimeout := minDuration(remaining, 25*time.Second)
		log.Printf("RewriteResumeContent: trying model=%s", modelName)
		ctxModel, cancelModel := context.WithTimeout(ctx, perModelTimeout)
		rawOut, lastErr = requestAIWithModel(ctxModel, client, modelName, systemPrompt, userPrompt)
		cancelModel()
		if lastErr == nil {
			usedModel = modelName
			break
		}
		log.Printf("RewriteResumeContent: model=%s failed: %v", modelName, lastErr)
	}
	if lastErr != nil {
		log.Printf("RewriteResumeContent: all models failed, falling back to local rewrite")
		rawFallback, revisedFallback, changedFallback, err := fallbackRewriteResumeContent(content, sanitizedAnswers)
		return rawFallback, revisedFallback, changedFallback, "AI 模型当前超时，已根据你的补充信息生成一版本地模块草稿。", err
	}

	log.Printf("RewriteResumeContent: model=%s succeeded", usedModel)
	var rewriteRes RewriteResult
	if err := json.Unmarshal([]byte(rawOut), &rewriteRes); err != nil {
		log.Printf("RewriteResumeContent: JSON parsing failed: %v", err)
		if sub := extractJSONObject(rawOut); sub != "" && json.Unmarshal([]byte(sub), &rewriteRes) == nil {
			log.Printf("RewriteResumeContent: best effort extraction succeeded")
		} else {
			log.Printf("RewriteResumeContent: best effort extraction failed, using fallback rewrite")
			rawFallback, revisedFallback, changedFallback, fbErr := fallbackRewriteResumeContent(content, sanitizedAnswers)
			return rawFallback, revisedFallback, changedFallback, "AI 返回格式异常，已根据你的补充信息生成一版本地模块草稿。", fbErr
		}
	}

	v2, err := ParseResumeContentV2(content)
	if err != nil {
		return "", ResumeContentV2{}, nil, "", err
	}
	rewritten, changed := mergeModuleUpdates(v2, rewriteRes.ModuleUpdates)
	summary := strings.TrimSpace(rewriteRes.Summary)
	if summary == "" {
		summary = "已根据你的补充信息生成一版新的模块内容，基础信息保持不变。"
	}
	return rawOut, rewritten, changed, summary, nil
}
