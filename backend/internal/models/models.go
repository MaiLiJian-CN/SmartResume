package models

import (
    "time"

    "gorm.io/datatypes"
)

type User struct {
    ID           uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
    Email        string    `json:"email" gorm:"uniqueIndex;size:255;not null"`
    PasswordHash string    `json:"-" gorm:"size:255;not null"`
    Nickname     string    `json:"nickname" gorm:"size:64;not null"`
    CreatedAt    time.Time `json:"created_at"`
}

type Resume struct {
    ID        uint64         `json:"id" gorm:"primaryKey;autoIncrement"`
    UserID    uint64         `json:"user_id" gorm:"index;not null"`
    Title     string         `json:"title" gorm:"size:255;not null"`
    Content   datatypes.JSON `json:"content" gorm:"type:json;not null"`
    CreatedAt time.Time      `json:"created_at"`
    UpdatedAt time.Time      `json:"updated_at"`
}

type AiReport struct {
    ID        uint64    `json:"id" gorm:"primaryKey;autoIncrement"`
    ResumeID  uint64    `json:"resume_id" gorm:"index;not null"`
    UserID    uint64    `json:"user_id" gorm:"index;not null"`
    Analysis  string    `json:"analysis" gorm:"type:mediumtext;not null"`
    CreatedAt time.Time `json:"created_at"`
}
