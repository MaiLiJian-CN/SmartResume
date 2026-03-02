package main

import (
	"encoding/json"
	"flag"
	"log"

	"smartresume-backend/config"
	"smartresume-backend/internal/models"
	"smartresume-backend/internal/services"
)

func main() {
	var (
		dryRun = flag.Bool("dry-run", true, "print changes without writing to DB")
		batch  = flag.Int("batch", 200, "batch size")
		limit  = flag.Int("limit", 0, "max rows to process (0 = no limit)")
	)
	flag.Parse()

	cfg := config.Load()
	db := services.InitDB(cfg)

	var total, updated int
	var lastID uint64

	for {
		var rows []models.Resume
		q := db.Order("id asc").Where("id > ?", lastID).Limit(*batch)
		if *limit > 0 {
			remain := *limit - total
			if remain <= 0 {
				break
			}
			if remain < *batch {
				q = q.Limit(remain)
			}
		}
		if err := q.Find(&rows).Error; err != nil {
			log.Fatalf("query failed: %v", err)
		}
		if len(rows) == 0 {
			break
		}

		for _, r := range rows {
			lastID = r.ID
			total++

			normalized, err := services.NormalizeResumeContentToV2(json.RawMessage(r.Content))
			if err != nil {
				log.Printf("skip resume id=%d user_id=%d: normalize failed: %v", r.ID, r.UserID, err)
				continue
			}

			// If content already equals canonical v2, skip.
			if string(normalized) == string(r.Content) && r.SchemaVersion == 2 {
				continue
			}

			v2, _ := services.ParseResumeContentV2(json.RawMessage(normalized))
			templateID := services.TemplateIDFromV2(v2)

			if *dryRun {
				log.Printf("[dry-run] upgrade resume id=%d user_id=%d template_id=%q", r.ID, r.UserID, templateID)
				continue
			}

			if err := db.Model(&models.Resume{}).
				Where("id = ?", r.ID).
				Updates(map[string]any{
					"content":        normalized,
					"schema_version": 2,
					"template_id":    templateID,
				}).Error; err != nil {
				log.Printf("update failed resume id=%d: %v", r.ID, err)
				continue
			}
			updated++
		}
	}

	log.Printf("migrate_resumes_v2 done. total=%d updated=%d dry_run=%v", total, updated, *dryRun)
}
