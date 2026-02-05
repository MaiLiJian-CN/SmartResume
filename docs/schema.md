# 数据库结构（V1）

与接口契约一致，JSON 字段用于简历内容存储。

## users

- `id` BIGINT UNSIGNED PK
- `email` VARCHAR(255) UNIQUE
- `password_hash` VARCHAR(255)
- `nickname` VARCHAR(64)
- `created_at` TIMESTAMP

## resumes

- `id` BIGINT UNSIGNED PK
- `user_id` BIGINT UNSIGNED FK -> users.id
- `title` VARCHAR(255)
- `content` JSON
- `created_at` TIMESTAMP
- `updated_at` TIMESTAMP

## ai_reports

- `id` BIGINT UNSIGNED PK
- `resume_id` BIGINT UNSIGNED FK -> resumes.id
- `user_id` BIGINT UNSIGNED FK -> users.id
- `analysis` MEDIUMTEXT
- `created_at` TIMESTAMP

SQL 见：`backend/storage/migrations/001_init.sql`
