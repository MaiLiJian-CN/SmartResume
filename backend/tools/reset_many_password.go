package main

import (
    "fmt"
    "log"
    "time"

    "golang.org/x/crypto/bcrypt"
    "gorm.io/driver/mysql"
    "gorm.io/gorm"

    "smartresume-backend/config"
    "smartresume-backend/internal/models"
)

func main() {
    cfg := config.Load()

    db, err := gorm.Open(mysql.Open(cfg.MySQLDsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("db connect failed: %v", err)
    }

    // new password
    newPass := "123456"
    hash, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
    if err != nil {
        log.Fatalf("bcrypt generate failed: %v", err)
    }

    // Try to find user by nickname 'many'
    var u models.User
    if err := db.Where("nickname = ?", "many").First(&u).Error; err != nil {
        log.Fatalf("user 'many' not found: %v", err)
    }

    now := time.Now()
    updates := map[string]any{
        "password_hash":    string(hash),
        "login_fail_count": 0,
        "last_login_fail_at": nil,
        "locked_until":       nil,
        "updated_at":         now,
    }

    if err := db.Model(&models.User{}).Where("id = ?", u.ID).Updates(updates).Error; err != nil {
        log.Fatalf("update user failed: %v", err)
    }

    fmt.Printf("password for user 'many' (id=%d) updated successfully\n", u.ID)
}
