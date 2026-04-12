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
	"strconv"
	"strings"
	"time"

	"github.com/volcengine/volcengine-go-sdk/service/arkruntime"
	"github.com/volcengine/volcengine-go-sdk/service/arkruntime/model"
	"github.com/volcengine/volcengine-go-sdk/volcengine"
)

// Suggestion represents one actionable optimization suggestion.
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

type analyzeResult struct {
	Summary        string           `json:"summary"`
	OverallScore   int              `json:"overall_score,omitempty"`
	ScoreBreakdown []ScoreDimension `json:"score_breakdown,omitempty"`
	Suggestions    []Suggestion     `json:"suggestions"`
	Advice         string           `json:"advice,omitempty"`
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
	// 1) process env (preferred)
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

	// 2) .env files (for local dev where key is not exported)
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

	// 1) explicit runtime env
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

	// 2) .env files for local dev
	for _, p := range []string{".env", "backend/.env"} {
		add(loadDotEnvKey(p, "ARK_MODEL", "AI_MODEL", "ARK_ENDPOINT_ID", "AI_ENDPOINT_ID", "VOLCENGINE_MODEL", "MODEL"))
		addCSV(loadDotEnvKey(p, "ARK_MODEL_FALLBACKS", "AI_MODEL_FALLBACKS", "ARK_ENDPOINT_FALLBACKS", "AI_ENDPOINT_FALLBACKS", "VOLCENGINE_MODEL_FALLBACKS", "MODEL_FALLBACKS"))
	}

	// 3) built-in fallback candidates
	add("doubao-seed-1-8-251228")
	add("doubao-1-5-pro-32k-250115")
	add("doubao-1-5-lite-32k-250115")
	add("doubao-pro-32k")
	add("doubao-lite-32k")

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
	// Some local environments set an invalid sink proxy (127.0.0.1:9),
	// causing all Ark traffic to fail unexpectedly.
	if (host == "127.0.0.1" || host == "localhost") && port == "9" {
		return true
	}
	return false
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

	// Avoid hanging sockets during model calls.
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

func isModelNotOpenErr(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "ModelNotOpen") || strings.Contains(s, "has not activated the model")
}

func isModelAccessErr(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "InvalidEndpointOrModel.NotFound") ||
		strings.Contains(s, "does not exist or you do not have access")
}

func fallbackAnalyzeByRules(content []byte, maxSuggestions int) (string, *analyzeResult) {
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

	res := analyzeResult{
		Summary:     "AI provider unavailable, fallback suggestions generated by local rules.",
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
		add("basic.name", "Missing name", "Fill in your real name.", "high")
	}
	if strings.TrimSpace(doc.Basic.Phone) == "" {
		add("basic.phone", "Missing phone", "Add a reachable phone number.", "high")
	}
	if strings.TrimSpace(doc.Basic.Email) == "" {
		add("basic.email", "Missing email", "Add a professional email address.", "high")
	}

	hasSkills := false
	numberHint := regexp.MustCompile(`\d+|%|kpi|KPI|improve|increase|reduce|growth`)
	if doc.Modules != nil {
		for mi, m := range doc.Modules {
			lowerID := strings.ToLower(strings.TrimSpace(m.ID))
			lowerTitle := strings.ToLower(strings.TrimSpace(m.Title))
			if strings.Contains(lowerID, "skill") || strings.Contains(lowerTitle, "skill") {
				hasSkills = true
			}

			if m.Type == "text" && strings.TrimSpace(m.ContentHTML) == "" {
				add(fmt.Sprintf("modules[%d].content_html", mi), "Module content is empty", "Add concrete points to this module.", "medium")
			}
			if m.Type != "list" {
				continue
			}

			if m.Items != nil {
				for ii, it := range m.Items {
					t := strings.TrimSpace(it.DetailHTML)
					if t == "" {
						add(fmt.Sprintf("modules[%d].items[%d].detail_html", mi, ii), "Experience detail is empty", "Describe responsibilities and measurable outcomes.", "high")
						continue
					}
					if !numberHint.MatchString(t) {
						add(fmt.Sprintf("modules[%d].items[%d].detail_html", mi, ii), "Lack of quantified impact", "Add measurable outcomes (%, scale, time, count).", "medium")
					}
				}
			}
		}
	}

	if !hasSkills {
		add("modules", "No dedicated skills module", "Add a skills section with tools/framework proficiency.", "medium")
	}

	if len(res.Suggestions) == 0 {
		res.Summary = "Resume structure is complete. Continue polishing wording and job-keyword alignment."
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

	for attempt := 0; attempt < maxRetries; attempt++ {
		if attempt > 0 {
			// Wait before retrying
			timer := time.NewTimer(retryDelay * time.Duration(attempt))
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return "", ctx.Err()
			}
		}

		maxTokens := 900
		temperature := float32(0.2)
		responseJSON := model.ResponseFormat{
			Type: model.ResponseFormatJsonObject,
		}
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

// AnalyzeContent sends the resume JSON to the AI provider and returns
// raw model output and parsed suggestions when possible.
func AnalyzeContent(ctx context.Context, content []byte, maxSuggestions int) (raw string, parsed *analyzeResult, err error) {
	apiKey := resolveArkAPIKey()
	models := resolveArkModels()
	baseURL := resolveArkBaseURL()

	log.Printf("AnalyzeContent: apiKey length=%d, models count=%d, baseURL=%s, models=%v", len(apiKey), len(models), baseURL, models)

	// If no API key or models are configured, use rule-based fallback
	if apiKey == "" || len(models) == 0 {
		log.Printf("AnalyzeContent: no API key or models configured, using rule-based fallback")
		rawFallback, parsedFallback := fallbackAnalyzeByRules(content, maxSuggestions)
		return rawFallback, parsedFallback, nil
	}

	timeout := resolveAITimeout()
	disableProxy := resolveDisableProxy()
	log.Printf("AnalyzeContent: using timeout=%v, disableProxy=%v, models=%v", timeout, disableProxy, models)

	ctx2, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	httpClient := newArkHTTPClient(timeout, disableProxy)
	client := arkruntime.NewClientWithApiKey(
		apiKey,
		arkruntime.WithBaseUrl(baseURL),
		arkruntime.WithHTTPClient(httpClient),
	)

	systemPrompt := `你是一名资深中文简历顾问和招聘评审官。输入为 schema-v2 的简历 JSON。
你必须只输出合法 JSON，结构固定为：
{
  "summary": "不超过90字的总评",
  "overall_score": 0,
  "score_breakdown": [
    {"key":"quantified_impact","label":"成果量化","score":0,"comment":"不超过30字"},
    {"key":"job_alignment","label":"岗位匹配","score":0,"comment":"不超过30字"},
    {"key":"clarity","label":"表达质量","score":0,"comment":"不超过30字"},
    {"key":"completeness","label":"结构完整","score":0,"comment":"不超过30字"},
    {"key":"skills_strength","label":"技能竞争力","score":0,"comment":"不超过30字"}
  ],
  "suggestions": [
    {"path":"","issue":"","suggestion":"","severity":"low|medium|high"}
  ],
  "advice": "不超过120字"
}
要求：
1) 所有自然语言字段必须使用简体中文。
2) 评分范围 0-100，10 分为步长，评分要有区分度，不能虚高。
3) 若存在模板占位内容、缺少量化成果、岗位目标模糊、时间冲突，必须明显扣分并指出。
4) suggestions 必须可执行、贴近招聘视角，issue 不超过20字，suggestion 不超过70字。
5) suggestions 数量不超过用户要求上限。`

	userPrompt := fmt.Sprintf(
		"简历 JSON：\n%s\n\n请先给出专业评分，再返回最多 %d 条最关键的改写建议。每条建议都必须包含 JSONPath 风格 path，并指出问题与改写方向。",
		strings.TrimSpace(string(content)),
		maxSuggestions,
	)

	var (
		rawOut    string
		lastErr   error
		usedModel string
	)
	for _, modelName := range models {
		modelName = strings.TrimSpace(modelName)
		if modelName == "" {
			continue
		}
		log.Printf("AnalyzeContent: trying model=%s", modelName)
		rawOut, lastErr = requestAIWithModel(ctx2, client, modelName, systemPrompt, userPrompt)
		if lastErr == nil {
			usedModel = modelName
			break
		}
		log.Printf("AnalyzeContent: model=%s failed: %v", modelName, lastErr)
	}

	if lastErr != nil {
		// Always fallback to rule-based analyzer on any error
		log.Printf("AnalyzeContent: all models failed, falling back to rule-based analyzer")
		rawFallback, parsedFallback := fallbackAnalyzeByRules(content, maxSuggestions)
		return rawFallback, parsedFallback, nil
	}

	log.Printf("AnalyzeContent: model=%s succeeded", usedModel)

	log.Printf("AnalyzeContent: parsing AI response")
	var parsedRes analyzeResult
	decErr := json.Unmarshal([]byte(rawOut), &parsedRes)
	if decErr != nil {
		log.Printf("AnalyzeContent: JSON parsing failed: %v, trying best effort extraction", decErr)
		// Best effort: extract the first JSON object in output.
		start := strings.Index(rawOut, "{")
		end := strings.LastIndex(rawOut, "}")
		if start >= 0 && end > start {
			sub := rawOut[start : end+1]
			if json.Unmarshal([]byte(sub), &parsedRes) == nil {
				log.Printf("AnalyzeContent: best effort extraction succeeded")
				return rawOut, &parsedRes, nil
			}
			log.Printf("AnalyzeContent: best effort extraction failed")
		}
		return rawOut, nil, nil
	}

	log.Printf("AnalyzeContent: analysis completed successfully")
	return rawOut, &parsedRes, nil
}
