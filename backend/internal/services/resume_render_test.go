package services

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderResumeHTMLInlinesUploadedAvatar(t *testing.T) {
	avatarDir := filepath.Join(UploadsRootDir(), "test-agent")
	if err := os.MkdirAll(avatarDir, 0o755); err != nil {
		t.Fatalf("mkdir uploads dir: %v", err)
	}

	avatarPath := filepath.Join(avatarDir, "avatar.png")
	avatarData := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x02, 0x00, 0x00, 0x00, 0x90, 0x77, 0x53,
		0xde, 0x00, 0x00, 0x00, 0x0c, 0x49, 0x44, 0x41,
		0x54, 0x08, 0xd7, 0x63, 0xf8, 0xcf, 0xc0, 0x00,
		0x00, 0x03, 0x01, 0x01, 0x00, 0xc9, 0xfe, 0x92,
		0xef, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e,
		0x44, 0xae, 0x42, 0x60, 0x82,
	}
	if err := os.WriteFile(avatarPath, avatarData, 0o644); err != nil {
		t.Fatalf("write avatar file: %v", err)
	}
	t.Cleanup(func() {
		_ = os.Remove(avatarPath)
		_ = os.RemoveAll(avatarDir)
	})

	v2 := ResumeContentV2{
		SchemaVersion: 2,
		Basic: map[string]any{
			"name":       "测试用户",
			"avatar_url": "/uploads/test-agent/avatar.png",
		},
		Modules: []ResumeModuleV2{},
		Settings: map[string]any{
			"template_id": "classic",
		},
	}

	html, err := RenderResumeHTML(v2, "测试简历", "http://127.0.0.1:8080")
	if err != nil {
		t.Fatalf("render html: %v", err)
	}
	if !strings.Contains(html, `<img src="data:image/png;base64,`) {
		t.Fatalf("expected inline avatar data url, html=%s", html)
	}
	if strings.Contains(html, "#ZgotmplZ") {
		t.Fatalf("avatar url should not be sanitized to #ZgotmplZ, html=%s", html)
	}
}
