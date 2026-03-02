package models

import (
	"time"

	"gorm.io/datatypes"
)

type User struct {
	ID              uint64     `json:"id" gorm:"primaryKey;autoIncrement"`
	Email           string     `json:"email" gorm:"uniqueIndex;size:255;not null"`
	PasswordHash    string     `json:"-" gorm:"size:255;not null"`
	Nickname        string     `json:"nickname" gorm:"size:64;not null"`
	LoginFailCount  uint8      `json:"login_fail_count" gorm:"not null;default:0"`
	LastLoginFailAt *time.Time `json:"-" gorm:"index"`
	LockedUntil     *time.Time `json:"locked_until" gorm:"index"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type Resume struct {
	ID            uint64         `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID        uint64         `json:"user_id" gorm:"index;not null"`
	Title         string         `json:"title" gorm:"size:255;not null"`
	SchemaVersion uint8          `json:"schema_version" gorm:"not null;default:2"`
	TemplateID    string         `json:"template_id" gorm:"size:64;not null;default:''"`
	Content       datatypes.JSON `json:"content" gorm:"type:json;not null"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type AiReport struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	ResumeID  uint64    `json:"resume_id" gorm:"index;not null"`
	UserID    uint64    `json:"user_id" gorm:"index;not null"`
	Analysis  string    `json:"analysis" gorm:"type:mediumtext;not null"`
	CreatedAt time.Time `json:"created_at"`
}

// ResumeTemplate stores a template definition for building resumes.
// Content is intentionally flexible JSON to support future template schema changes.
type ResumeTemplate struct {
	ID            string         `json:"id" gorm:"primaryKey;size:64"`
	Name          string         `json:"name" gorm:"size:128;not null"`
	Description   string         `json:"description" gorm:"size:512;not null"`
	Thumbnail     string         `json:"thumbnail" gorm:"size:255;not null"`
	SchemaVersion uint8          `json:"schema_version" gorm:"not null;default:1"`
	Content       datatypes.JSON `json:"content" gorm:"type:json;not null"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

// Review is a user feedback entry shown on the dashboard.
type Review struct {
	ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID    uint64    `json:"user_id" gorm:"index;not null"`
	Content   string    `json:"content" gorm:"type:text;not null"`
	CreatedAt time.Time `json:"created_at"`
}
