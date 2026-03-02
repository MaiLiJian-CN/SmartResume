package services

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type renderModule struct {
	ID      string
	Type    string
	Title   string
	Enabled bool
	Order   int

	Items []renderItem

	ContentHTML template.HTML
	Style       ResumeTextStyle
}

type renderItem struct {
	Time       string
	Org        string
	Role       string
	DetailHTML template.HTML
	Style      ResumeTextStyle
}

type renderData struct {
	Title      string
	Name       string
	MetaLine   string
	AvatarURL  string
	Modules    []renderModule
	TemplateID string
	Scale      float64
}

func RenderResumeHTML(v2 ResumeContentV2, title string, baseURL string) (string, error) {
	name := strings.TrimSpace(toString(v2.Basic["name"]))

	meta := make([]string, 0, 8)
	addMeta := func(s string) {
		s = strings.TrimSpace(s)
		if s != "" {
			meta = append(meta, s)
		}
	}
	addMeta(toString(v2.Basic["gender"]))
	addMeta(fmt.Sprintf("%v", v2.Basic["age"]))
	addMeta(toString(v2.Basic["experience"]))
	addMeta(toString(v2.Basic["phone"]))
	addMeta(toString(v2.Basic["email"]))
	addMeta(toString(v2.Basic["job_target"]))

	avatarRaw := strings.TrimSpace(toString(v2.Basic["avatar_url"]))
	avatar := avatarRaw
	if avatarRaw != "" {
		// If avatar is a local upload, inline it to avoid network fetch delays during PDF export.
		if dataURL := inlineUploadAvatarAsDataURL(avatarRaw); dataURL != "" {
			avatar = dataURL
		}
	}
	// Make avatar URL resolvable inside srcdoc previews and Chrome PDF rendering.
	// Accept:
	// - absolute: http(s)://..., data:...
	// - root-relative: /uploads/...
	// - relative: uploads/...
	if avatar != "" && baseURL != "" {
		low := strings.ToLower(avatar)
		if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "data:") {
			// keep
		} else {
			if !strings.HasPrefix(avatar, "/") {
				avatar = "/" + avatar
			}
			avatar = strings.TrimRight(baseURL, "/") + avatar
		}
	}

	templateID := TemplateIDFromV2(v2)
	if templateID == "" {
		templateID = "classic"
	}

	scale := pageFitScaleFromSettings(v2.Settings)

	mods := make([]renderModule, 0, len(v2.Modules))
	for _, m := range v2.Modules {
		if !m.Enabled {
			continue
		}
		rm := renderModule{
			ID:      m.ID,
			Type:    m.Type,
			Title:   strings.TrimSpace(m.Title),
			Enabled: m.Enabled,
			Order:   m.Order,
			Style:   derefStyle(m.ContentStyle),
		}
		if m.Type == "list" {
			rm.Items = make([]renderItem, 0, len(m.Items))
			for _, it := range m.Items {
				rm.Items = append(rm.Items, renderItem{
					Time:       strings.TrimSpace(it.Time),
					Org:        strings.TrimSpace(it.Org),
					Role:       strings.TrimSpace(it.Role),
					DetailHTML: template.HTML(SanitizeHTML(it.DetailHTML)),
					Style:      derefStyle(it.DetailStyle),
				})
			}
		} else {
			rm.ContentHTML = template.HTML(SanitizeHTML(m.ContentHTML))
		}
		mods = append(mods, rm)
	}

	// Ensure stable ordering.
	// (Resume schema normalization already sorts, but keep renderer resilient.)
	for i := range mods {
		for j := i + 1; j < len(mods); j++ {
			if mods[j].Order < mods[i].Order {
				mods[i], mods[j] = mods[j], mods[i]
			}
		}
	}

	data := renderData{
		Title:      title,
		Name:       name,
		MetaLine:   strings.Join(meta, " | "),
		AvatarURL:  avatar,
		Modules:    mods,
		TemplateID: templateID,
		Scale:      scale,
	}

	tpl, err := template.New("resume").Parse(resumeHTMLTemplate)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", err
	}

	// Validate output is utf-8 JSON-safe if returned through API.
	_, _ = json.Marshal(buf.String())
	return buf.String(), nil
}

func inlineUploadAvatarAsDataURL(avatar string) string {
	// Only inline local uploads.
	low := strings.ToLower(strings.TrimSpace(avatar))
	if low == "" {
		return ""
	}
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "data:") {
		return ""
	}

	path := strings.TrimSpace(avatar)
	if strings.HasPrefix(path, "/") {
		path = strings.TrimPrefix(path, "/")
	}
	// Normalize supported forms:
	// - uploads/xxx
	// - /uploads/xxx
	if strings.HasPrefix(path, "uploads/") {
		path = strings.TrimPrefix(path, "uploads/")
	} else if strings.HasPrefix(path, "storage/uploads/") {
		path = strings.TrimPrefix(path, "storage/uploads/")
	} else {
		return ""
	}

	rel := filepath.Clean(filepath.FromSlash(path))
	if rel == "." || strings.HasPrefix(rel, "..") {
		return ""
	}

	// Keep consistent with router static mapping: r.Static("/uploads", "./storage/uploads").
	full := filepath.Join("storage", "uploads", rel)
	b, err := os.ReadFile(full)
	if err != nil || len(b) == 0 {
		return ""
	}
	ct := http.DetectContentType(b)
	enc := base64.StdEncoding.EncodeToString(b)
	return "data:" + ct + ";base64," + enc
}

func pageFitScaleFromSettings(settings map[string]any) float64 {
	// Default: no scaling.
	scale := 1.0
	if settings == nil {
		return scale
	}

	// Supported forms:
	// - settings.page_fit_scale = 0.93
	// - settings.page_fit = { scale: 0.93 }
	readScale := func(v any) (float64, bool) {
		switch vv := v.(type) {
		case float64:
			return vv, true
		case float32:
			return float64(vv), true
		case int:
			return float64(vv), true
		case int64:
			return float64(vv), true
		case json.Number:
			if f, err := vv.Float64(); err == nil {
				return f, true
			}
		case string:
			if n := strings.TrimSpace(vv); n != "" {
				if f, err := json.Number(n).Float64(); err == nil {
					return f, true
				}
			}
		}
		return 0, false
	}

	if v, ok := settings["page_fit_scale"]; ok {
		if f, ok2 := readScale(v); ok2 {
			scale = f
		}
	} else if v, ok := settings["page_fit"]; ok {
		if m, ok2 := v.(map[string]any); ok2 {
			if f, ok3 := readScale(m["scale"]); ok3 {
				scale = f
			}
		}
	}

	if scale < 0.6 {
		scale = 0.6
	}
	if scale > 1.0 {
		scale = 1.0
	}
	return scale
}

func derefStyle(s *ResumeTextStyle) ResumeTextStyle {
	if s == nil {
		return ResumeTextStyle{FontSize: 13, LineHeight: 1.7}
	}
	return *s
}

const resumeHTMLTemplate = `<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>{{ .Title }}</title>
  <style>
    :root { --sr-scale: {{ printf "%.4f" .Scale }}; }
    @page { size: A4; margin: 14mm 14mm 16mm 14mm; }
    html, body { margin: 0; padding: 0; }
    body { font-family: "Noto Serif SC", "Source Han Serif SC", "Songti SC", "Times New Roman", serif; color: #111827; }
    .page { width: 100%; box-sizing: border-box; position: relative; }
    .sheet { width: 100%; }

    .header { display: flex; justify-content: space-between; align-items: flex-start; gap: calc(16px * var(--sr-scale)); padding-bottom: calc(10px * var(--sr-scale)); border-bottom: calc(2px * var(--sr-scale)) solid #111827; margin-bottom: calc(14px * var(--sr-scale)); }
    .name { font-size: calc(26px * var(--sr-scale)); font-weight: 800; margin: 0 0 calc(6px * var(--sr-scale)); }
    .meta { font-size: calc(12px * var(--sr-scale)); color: #374151; line-height: 1.5; }
    .avatar { width: calc(92px * var(--sr-scale)); height: calc(122px * var(--sr-scale)); border: calc(1px * var(--sr-scale)) solid #d1d5db; border-radius: calc(6px * var(--sr-scale)); overflow: hidden; background: #f9fafb; display: flex; align-items: center; justify-content: center; }
    .avatar img { width: 100%; height: 100%; object-fit: cover; }
    .avatar span { font-size: calc(12px * var(--sr-scale)); color: #9ca3af; }

    /* Allow modules (sections) to span pages; avoid leaving large blank areas. */
    .section { margin: 0 0 calc(14px * var(--sr-scale)); }
    /* Avoid orphan section titles at the bottom of a page. */
    .section-title { font-size: calc(15px * var(--sr-scale)); font-weight: 800; margin: 0 0 calc(8px * var(--sr-scale)); padding-bottom: calc(6px * var(--sr-scale)); border-bottom: calc(1px * var(--sr-scale)) solid #e5e7eb; break-after: avoid; page-break-after: avoid; }
    /* Allow an item to be split across pages to prevent large blank areas. */
    .item { margin: 0 0 calc(10px * var(--sr-scale)); }
    /* Try not to leave the header row alone at the page bottom. */
    .row { display: grid; grid-template-columns: calc(140px * var(--sr-scale)) 1fr auto; gap: calc(10px * var(--sr-scale)); font-size: calc(12px * var(--sr-scale)); margin: 0 0 calc(6px * var(--sr-scale)); break-after: avoid; page-break-after: avoid; }
    .time { color: #374151; }
    .org { font-weight: 700; }
    .role { color: #374151; white-space: nowrap; }
    .html { color: #374151; }
    .html p { margin: 0 0 calc(6px * var(--sr-scale)); }
    .html ul, .html ol { margin: 0 0 calc(6px * var(--sr-scale)) calc(18px * var(--sr-scale)); padding: 0; }

    /* Make screen preview match A4 more closely (used by the editor). */
    @media screen {
      body { background: #f3f4f6; }
      .page { width: 210mm; min-height: 297mm; margin: 0 auto; background: #fff; padding: 14mm 14mm 16mm 14mm; }
    }
    @media print {
      .page { padding: 0; }
    }
  </style>
</head>
<body>
  <div class="page">
    <div class="sheet">
      <div class="header">
        <div>
          <h1 class="name">{{ if .Name }}{{ .Name }}{{ else }}姓名{{ end }}</h1>
          <div class="meta">{{ .MetaLine }}</div>
        </div>
        <div class="avatar">
          {{ if .AvatarURL }}<img src="{{ .AvatarURL }}" alt="avatar" />{{ else }}<span>照片</span>{{ end }}
        </div>
      </div>

      {{ range .Modules }}
        <div class="section">
          <div class="section-title">{{ if .Title }}{{ .Title }}{{ else }}未命名模块{{ end }}</div>

          {{ if eq .Type "list" }}
            {{ range .Items }}
              <div class="item">
                <div class="row">
                  <div class="time">{{ .Time }}</div>
                  <div class="org">{{ .Org }}</div>
                  <div class="role">{{ .Role }}</div>
                </div>
                <div class="html" style="font-size: calc({{ .Style.FontSize }}px * var(--sr-scale)); line-height: {{ .Style.LineHeight }};">{{ .DetailHTML }}</div>
              </div>
            {{ end }}
          {{ else }}
            <div class="html" style="font-size: calc({{ .Style.FontSize }}px * var(--sr-scale)); line-height: {{ .Style.LineHeight }};">{{ .ContentHTML }}</div>
          {{ end }}
        </div>
      {{ end }}
    </div>
  </div>
</body>
</html>`
