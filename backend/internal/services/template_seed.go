package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"smartresume-backend/internal/models"
)

type templateSeedFile struct {
	ID            string          `json:"id"`
	Name          string          `json:"name"`
	Description   string          `json:"description"`
	Thumbnail     string          `json:"thumbnail"`
	SchemaVersion uint8           `json:"schema_version"`
	Content       json.RawMessage `json:"content"`
}

// SeedTemplatesFromDir upserts templates from *.json files under dir.
// File format:
// { "id": "...", "name": "...", "description": "...", "thumbnail": "...", "schema_version": 1, "content": { ... } }
func SeedTemplatesFromDir(db *gorm.DB, dir string) (int, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0, err
	}

	files := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasSuffix(strings.ToLower(name), ".json") {
			files = append(files, filepath.Join(dir, name))
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return 0, fs.ErrNotExist
	}

	upserts := make([]models.ResumeTemplate, 0, len(files))
	for _, path := range files {
		b, err := os.ReadFile(path)
		if err != nil {
			return 0, err
		}
		var f templateSeedFile
		if err := json.Unmarshal(b, &f); err != nil {
			return 0, fmt.Errorf("parse template seed %s: %w", path, err)
		}
		f.ID = strings.TrimSpace(f.ID)
		f.Name = strings.TrimSpace(f.Name)
		f.Description = strings.TrimSpace(f.Description)
		f.Thumbnail = strings.TrimSpace(f.Thumbnail)
		if f.ID == "" || f.Name == "" || len(f.Content) == 0 {
			return 0, fmt.Errorf("invalid template seed %s: missing id/name/content", path)
		}
		if f.SchemaVersion == 0 {
			f.SchemaVersion = 1
		}

		normalized, err := NormalizeResumeContentToV2(f.Content)
		if err != nil {
			return 0, fmt.Errorf("invalid template seed %s: %w", path, err)
		}

		upserts = append(upserts, models.ResumeTemplate{
			ID:            f.ID,
			Name:          f.Name,
			Description:   f.Description,
			Thumbnail:     f.Thumbnail,
			SchemaVersion: 2,
			Content:       datatypes.JSON(normalized),
		})
	}

	if err := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "description", "thumbnail", "schema_version", "content", "updated_at"}),
	}).Create(&upserts).Error; err != nil {
		return 0, err
	}

	return len(upserts), nil
}

// EnsureTemplates attempts to seed templates when the table is empty.
// It first tries file seeds under ./storage/templates, then falls back to in-code defaults.
func EnsureTemplates(db *gorm.DB) error {
	var cnt int64
	if err := db.Model(&models.ResumeTemplate{}).Count(&cnt).Error; err != nil {
		return err
	}
	if cnt > 0 {
		return nil
	}

	if _, err := SeedTemplatesFromDir(db, "./storage/templates"); err == nil {
		return nil
	}

	// Fallback: seed minimal defaults if seed files aren't present.
	// This keeps dev environments usable even without template files.
	seeds, err := defaultTemplateSeeds()
	if err != nil {
		return err
	}
	if len(seeds) == 0 {
		return errors.New("no default templates to seed")
	}

	return db.Create(&seeds).Error
}

func defaultTemplateSeeds() ([]models.ResumeTemplate, error) {
	base := DefaultResumeContentV2()
	b, err := json.Marshal(base)
	if err != nil {
		return nil, err
	}
	return []models.ResumeTemplate{
		{ID: "classic", Name: "经典模板", Description: "适合校招/社招，简洁清晰", Thumbnail: "/templates/classic.svg", SchemaVersion: 2, Content: datatypes.JSON(b)},
		{ID: "modern", Name: "现代模板", Description: "信息密度更高，适合技术岗位", Thumbnail: "/templates/modern.svg", SchemaVersion: 2, Content: datatypes.JSON(b)},
		{ID: "minimal", Name: "极简模板", Description: "极简排版，突出重点", Thumbnail: "/templates/minimal.svg", SchemaVersion: 2, Content: datatypes.JSON(b)},
	}, nil
}
