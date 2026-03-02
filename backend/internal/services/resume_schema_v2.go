package services

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"gorm.io/datatypes"
)

// ResumeContentV2 is the canonical resume storage schema for the new editor.
// It is intentionally minimal: "basic" + "modules". Each module is either list or text.
//
// list module item:
//
//	line1: time/org/role
//	line2: detail_html
//
// text module:
//
//	title + content_html
type ResumeContentV2 struct {
	SchemaVersion uint8            `json:"schema_version"`
	Basic         map[string]any   `json:"basic"`
	Modules       []ResumeModuleV2 `json:"modules"`
	Settings      map[string]any   `json:"settings,omitempty"`
}

type ResumeModuleV2 struct {
	ID           string           `json:"id"`
	Type         string           `json:"type"` // "list" | "text"
	Title        string           `json:"title"`
	Enabled      bool             `json:"enabled"`
	Order        int              `json:"order"`
	Items        []ResumeItemV2   `json:"items,omitempty"`        // list
	ContentHTML  string           `json:"content_html,omitempty"` // text
	ContentStyle *ResumeTextStyle `json:"content_style,omitempty"`
}

type ResumeItemV2 struct {
	Time        string           `json:"time"`
	Org         string           `json:"org"`
	Role        string           `json:"role"`
	DetailHTML  string           `json:"detail_html"`
	DetailStyle *ResumeTextStyle `json:"detail_style,omitempty"`
}

type ResumeTextStyle struct {
	FontSize   int     `json:"font_size"`
	LineHeight float64 `json:"line_height"`
}

func DefaultResumeContentV2() ResumeContentV2 {
	// Keep these defaults close to current v1 DefaultResumeContent values.
	return ResumeContentV2{
		SchemaVersion: 2,
		Basic: map[string]any{
			"name":       "简小历",
			"gender":     "男",
			"age":        20,
			"experience": "在校生",
			"phone":      "13366668888",
			"email":      "user@jianliben.com",
			"avatar_url": "",
			"education":  "本科",
			"job_target": "意向岗位",
			"status":     "未在职，目前正在找工作",
		},
		Modules: []ResumeModuleV2{
			{
				ID:      "education",
				Type:    "list",
				Title:   "教育背景",
				Enabled: true,
				Order:   10,
				Items: []ResumeItemV2{
					{Time: "2014/09-2017/06", Org: "XX大学", Role: "XX学历-XX专业", DetailHTML: "<p>主修课程：尽量填写和意向岗位相关的主修课程</p>", DetailStyle: defaultTextStyle()},
				},
			},
			{
				ID:      "internships",
				Type:    "list",
				Title:   "实习经历",
				Enabled: true,
				Order:   20,
				Items: []ResumeItemV2{
					{Time: "2016/03-2017/03", Org: "XX公司或XX实践", Role: "XX岗位或XX角色", DetailHTML: "<p>应届生可填写校内外的实践经历，说明你做了什么、用了哪些工具方法、取得什么成果</p>", DetailStyle: defaultTextStyle()},
				},
			},
			{
				ID:      "experience",
				Type:    "list",
				Title:   "工作经历",
				Enabled: true,
				Order:   30,
				Items: []ResumeItemV2{
					{Time: "2017/03-2018/03", Org: "XX公司", Role: "XX岗位", DetailHTML: "<p>你负责了什么事情，运用了哪些工具和方法，取得了什么成果，分条陈列</p>", DetailStyle: defaultTextStyle()},
				},
			},
			{
				ID:      "projects",
				Type:    "list",
				Title:   "项目经历",
				Enabled: true,
				Order:   40,
				Items: []ResumeItemV2{
					{Time: "2016/03-2017/03", Org: "XX项目", Role: "XX角色", DetailHTML: "<p>你负责了什么事情，运用了哪些工具和方法，取得了什么成果，分条陈列</p>", DetailStyle: defaultTextStyle()},
				},
			},
			{
				ID:           "skills",
				Type:         "text",
				Title:        "专业技能",
				Enabled:      true,
				Order:        50,
				ContentHTML:  "<ul><li>能熟练使用XX工具做XX工作</li><li>有XX技能实践经验，能完成XX工作</li><li>取得XX证书，能熟练处理XX工作</li></ul>",
				ContentStyle: defaultTextStyle(),
			},
			{
				ID:           "self_evaluation",
				Type:         "text",
				Title:        "自我评价",
				Enabled:      true,
				Order:        60,
				ContentHTML:  "<ul><li>个人技能、知识描述</li><li>个人能力、特长描述</li><li>个人性格、特点描述</li></ul>",
				ContentStyle: defaultTextStyle(),
			},
		},
		Settings: map[string]any{
			"template_id": "classic",
		},
	}
}

func defaultTextStyle() *ResumeTextStyle {
	return &ResumeTextStyle{FontSize: 13, LineHeight: 1.7}
}

func MarshalResumeContentV2(v ResumeContentV2) (datatypes.JSON, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return datatypes.JSON(b), nil
}

func TemplateIDFromV2(v ResumeContentV2) string {
	if v.Settings == nil {
		return ""
	}
	if s, ok := v.Settings["template_id"]; ok {
		return strings.TrimSpace(toString(s))
	}
	return ""
}

func ParseResumeContentV2(raw json.RawMessage) (ResumeContentV2, error) {
	var v ResumeContentV2
	if err := json.Unmarshal(raw, &v); err != nil {
		return ResumeContentV2{}, err
	}
	if v.SchemaVersion == 0 {
		v.SchemaVersion = 2
	}
	return v, nil
}

// NormalizeResumeContentToV2 accepts empty/v1/v2 content, converts to v2, sanitizes HTML, validates,
// and returns canonical JSON ready to persist.
func NormalizeResumeContentToV2(raw json.RawMessage) (datatypes.JSON, error) {
	if len(raw) == 0 {
		v := DefaultResumeContentV2()
		v = sanitizeAndCanonicalizeV2(v)
		return MarshalResumeContentV2(v)
	}

	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, fmt.Errorf("content must be valid json: %w", err)
	}

	// v2 if modules exists.
	if _, ok := m["modules"]; ok {
		b, _ := json.Marshal(m)
		var v2 ResumeContentV2
		if err := json.Unmarshal(b, &v2); err != nil {
			return nil, fmt.Errorf("invalid v2 content: %w", err)
		}
		if v2.SchemaVersion == 0 {
			v2.SchemaVersion = 2
		}
		v2 = sanitizeAndCanonicalizeV2(v2)
		if err := validateV2(v2); err != nil {
			return nil, err
		}
		return MarshalResumeContentV2(v2)
	}

	// Otherwise treat as v1-ish and convert.
	v2 := ConvertV1MapToV2(m)
	v2 = sanitizeAndCanonicalizeV2(v2)
	if err := validateV2(v2); err != nil {
		return nil, err
	}
	return MarshalResumeContentV2(v2)
}

// ConvertV1MapToV2 maps current legacy structure into v2 modules.
// It is intentionally lossy but preserves most content in detail_html/content_html.
func ConvertV1MapToV2(v1 map[string]any) ResumeContentV2 {
	out := DefaultResumeContentV2()
	out.SchemaVersion = 2

	// basic mapping
	if b, ok := v1["basic"].(map[string]any); ok {
		for k, v := range b {
			switch k {
			case "avatar":
				out.Basic["avatar_url"] = toString(v)
			case "educationLevel":
				out.Basic["education"] = toString(v)
			case "role":
				out.Basic["job_target"] = toString(v)
			default:
				out.Basic[k] = v
			}
		}
	}
	// some older payloads keep contact separate
	if c, ok := v1["contact"].(map[string]any); ok {
		if toString(out.Basic["phone"]) == "" {
			out.Basic["phone"] = toString(c["phone"])
		}
		if toString(out.Basic["email"]) == "" {
			out.Basic["email"] = toString(c["email"])
		}
	}

	// intention -> text module (doesn't fit time/org/role model)
	if intention, ok := v1["intention"].(map[string]any); ok {
		html := "<ul>"
		for _, k := range []string{"position", "salary", "city", "jobType"} {
			val := strings.TrimSpace(toString(intention[k]))
			if val != "" {
				html += "<li>" + k + "：" + escapeText(val) + "</li>"
			}
		}
		html += "</ul>"
		out.Modules = append(out.Modules, ResumeModuleV2{
			ID:           "intention",
			Type:         "text",
			Title:        "求职意向",
			Enabled:      true,
			Order:        15,
			ContentHTML:  html,
			ContentStyle: defaultTextStyle(),
		})
	}

	// sections
	if rows, ok := v1["education"].([]any); ok {
		out.Modules = append(out.Modules, convertV1ListSection("education", "教育背景", 10, rows, func(r map[string]any) ResumeItemV2 {
			time := joinPeriod(r["period"])
			org := toString(r["school"])
			role := strings.TrimSpace(toString(r["degree"]) + "-" + toString(r["major"]))
			detail := "<p>" + escapeText(toString(r["courses"])) + "</p><p>" + escapeText(toString(r["ranking"])) + "</p>"
			return ResumeItemV2{Time: time, Org: org, Role: role, DetailHTML: detail}
		}))
	}
	if rows, ok := v1["internships"].([]any); ok {
		out.Modules = append(out.Modules, convertV1ListSection("internships", "实习经历", 20, rows, func(r map[string]any) ResumeItemV2 {
			return ResumeItemV2{
				Time:       joinPeriod(r["period"]),
				Org:        toString(r["company"]),
				Role:       toString(r["title"]),
				DetailHTML: "<p>" + escapeText(toString(r["responsibilities"])) + "</p>",
			}
		}))
	}
	if rows, ok := v1["experience"].([]any); ok {
		out.Modules = append(out.Modules, convertV1ListSection("experience", "工作经历", 30, rows, func(r map[string]any) ResumeItemV2 {
			d := "<p>" + escapeText(toString(r["intro"])) + "</p><p>" + escapeText(toString(r["responsibilities"])) + "</p>"
			return ResumeItemV2{Time: joinPeriod(r["period"]), Org: toString(r["company"]), Role: toString(r["title"]), DetailHTML: d}
		}))
	}
	if rows, ok := v1["projects"].([]any); ok {
		out.Modules = append(out.Modules, convertV1ListSection("projects", "项目经历", 40, rows, func(r map[string]any) ResumeItemV2 {
			d := "<p>" + escapeText(toString(r["description"])) + "</p><p>" + escapeText(toString(r["responsibilities"])) + "</p>"
			return ResumeItemV2{Time: joinPeriod(r["period"]), Org: toString(r["name"]), Role: toString(r["role"]), DetailHTML: d}
		}))
	}

	// skills/selfEvaluation
	if arr, ok := v1["skills"].([]any); ok {
		out.Modules = append(out.Modules, ResumeModuleV2{
			ID:           "skills",
			Type:         "text",
			Title:        "专业技能",
			Enabled:      true,
			Order:        50,
			ContentHTML:  ulFromArray(arr),
			ContentStyle: defaultTextStyle(),
		})
	}
	if arr, ok := v1["selfEvaluation"].([]any); ok {
		out.Modules = append(out.Modules, ResumeModuleV2{
			ID:           "self_evaluation",
			Type:         "text",
			Title:        "自我评价",
			Enabled:      true,
			Order:        60,
			ContentHTML:  ulFromArray(arr),
			ContentStyle: defaultTextStyle(),
		})
	}

	out = sanitizeAndCanonicalizeV2(out)
	return out
}

func convertV1ListSection(id, title string, order int, rows []any, fn func(map[string]any) ResumeItemV2) ResumeModuleV2 {
	items := make([]ResumeItemV2, 0, len(rows))
	for _, it := range rows {
		m, ok := it.(map[string]any)
		if !ok {
			continue
		}
		item := fn(m)
		if item.DetailStyle == nil {
			item.DetailStyle = defaultTextStyle()
		}
		items = append(items, item)
	}
	return ResumeModuleV2{ID: id, Type: "list", Title: title, Enabled: true, Order: order, Items: items}
}

func ulFromArray(arr []any) string {
	if len(arr) == 0 {
		return ""
	}
	html := "<ul>"
	for _, v := range arr {
		s := strings.TrimSpace(toString(v))
		if s == "" {
			continue
		}
		html += "<li>" + escapeText(s) + "</li>"
	}
	html += "</ul>"
	return html
}

func joinPeriod(v any) string {
	switch t := v.(type) {
	case []any:
		if len(t) >= 2 {
			a := strings.TrimSpace(toString(t[0]))
			b := strings.TrimSpace(toString(t[1]))
			if a != "" && b != "" {
				return a + "-" + b
			}
		}
	case []string:
		if len(t) >= 2 && t[0] != "" && t[1] != "" {
			return t[0] + "-" + t[1]
		}
	case string:
		return strings.TrimSpace(t)
	}
	return ""
}

func toString(v any) string {
	if v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return t
	default:
		b, _ := json.Marshal(t)
		return strings.Trim(string(b), "\"")
	}
}

// Very small HTML escaping for text we inject into html defaults.
func escapeText(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	s = strings.ReplaceAll(s, "'", "&#39;")
	return s
}

func validateV2(v ResumeContentV2) error {
	if v.SchemaVersion != 2 {
		return fmt.Errorf("unsupported schema_version: %d", v.SchemaVersion)
	}
	for i := range v.Modules {
		m := v.Modules[i]
		if strings.TrimSpace(m.ID) == "" {
			return fmt.Errorf("module id required")
		}
		if m.Type != "list" && m.Type != "text" {
			return fmt.Errorf("module %s invalid type: %s", m.ID, m.Type)
		}
		if m.Type == "list" {
			// Ensure items slice exists.
			if m.Items == nil {
				v.Modules[i].Items = []ResumeItemV2{}
			}
			for _, it := range m.Items {
				if it.DetailStyle != nil {
					if err := validateStyle(it.DetailStyle); err != nil {
						return fmt.Errorf("module %s invalid detail_style: %w", m.ID, err)
					}
				}
			}
		} else {
			if m.ContentStyle != nil {
				if err := validateStyle(m.ContentStyle); err != nil {
					return fmt.Errorf("module %s invalid content_style: %w", m.ID, err)
				}
			}
		}
	}
	return nil
}

func sanitizeAndCanonicalizeV2(v ResumeContentV2) ResumeContentV2 {
	if v.SchemaVersion == 0 {
		v.SchemaVersion = 2
	}
	if v.Basic == nil {
		v.Basic = map[string]any{}
	}

	for i := range v.Modules {
		if v.Modules[i].ID == "" {
			v.Modules[i].ID = fmt.Sprintf("module_%d", i+1)
		}
		v.Modules[i].Title = strings.TrimSpace(v.Modules[i].Title)
		if v.Modules[i].Type == "" {
			v.Modules[i].Type = "list"
		}

		if v.Modules[i].Type == "list" {
			for j := range v.Modules[i].Items {
				v.Modules[i].Items[j].Time = strings.TrimSpace(v.Modules[i].Items[j].Time)
				v.Modules[i].Items[j].Org = strings.TrimSpace(v.Modules[i].Items[j].Org)
				v.Modules[i].Items[j].Role = strings.TrimSpace(v.Modules[i].Items[j].Role)
				v.Modules[i].Items[j].DetailHTML = SanitizeHTML(v.Modules[i].Items[j].DetailHTML)
				if v.Modules[i].Items[j].DetailStyle == nil {
					v.Modules[i].Items[j].DetailStyle = defaultTextStyle()
				}
				canonicalizeStyle(v.Modules[i].Items[j].DetailStyle)
			}
		} else {
			v.Modules[i].ContentHTML = SanitizeHTML(v.Modules[i].ContentHTML)
			if v.Modules[i].ContentStyle == nil {
				v.Modules[i].ContentStyle = defaultTextStyle()
			}
			canonicalizeStyle(v.Modules[i].ContentStyle)
		}
	}

	// Keep stable ordering.
	sort.SliceStable(v.Modules, func(i, j int) bool {
		if v.Modules[i].Order == v.Modules[j].Order {
			return v.Modules[i].ID < v.Modules[j].ID
		}
		return v.Modules[i].Order < v.Modules[j].Order
	})

	return v
}

func validateStyle(s *ResumeTextStyle) error {
	if s.FontSize < 10 || s.FontSize > 32 {
		return fmt.Errorf("font_size out of range")
	}
	if s.LineHeight < 1.0 || s.LineHeight > 3.0 {
		return fmt.Errorf("line_height out of range")
	}
	return nil
}

func canonicalizeStyle(s *ResumeTextStyle) {
	if s.FontSize == 0 {
		s.FontSize = 13
	}
	if s.LineHeight == 0 {
		s.LineHeight = 1.7
	}
	// Clamp defensively.
	if s.FontSize < 10 {
		s.FontSize = 10
	}
	if s.FontSize > 32 {
		s.FontSize = 32
	}
	if s.LineHeight < 1.0 {
		s.LineHeight = 1.0
	}
	if s.LineHeight > 3.0 {
		s.LineHeight = 3.0
	}
}
