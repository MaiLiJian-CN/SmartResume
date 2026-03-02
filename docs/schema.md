# 数据库结构（V2）

数据库名：`smart_resume`（MySQL 8.0）。

迁移文件：`backend/storage/migrations/*.sql`（建议按文件名顺序执行）。

## users

- `id` BIGINT UNSIGNED PK
- `email` VARCHAR(255) UNIQUE
- `password_hash` VARCHAR(255)
- `nickname` VARCHAR(64)
- `login_fail_count` TINYINT UNSIGNED NOT NULL DEFAULT 0
- `last_login_fail_at` DATETIME(3) NULL
- `locked_until` DATETIME(3) NULL
- `created_at` DATETIME(3)
- `updated_at` DATETIME(3)

说明：

- 登录失败统计采用“3 分钟窗口”，达到 5 次则锁定 5 分钟。

## resumes

- `id` BIGINT UNSIGNED PK
- `user_id` BIGINT UNSIGNED INDEX
- `title` VARCHAR(255)
- `schema_version` TINYINT UNSIGNED DEFAULT 2
- `template_id` VARCHAR(64) DEFAULT ''
- `content` JSON（v2 模块化简历）
- `created_at` DATETIME(3)
- `updated_at` DATETIME(3)

## resume_templates

- `id` VARCHAR(64) PK（例：`classic`）
- `name` VARCHAR(128)
- `description` VARCHAR(512)
- `thumbnail` VARCHAR(255)
- `schema_version` TINYINT UNSIGNED
- `content` JSON（默认简历内容模板）
- `created_at` DATETIME(3)
- `updated_at` DATETIME(3)

## reviews

- `id` BIGINT UNSIGNED PK
- `user_id` BIGINT UNSIGNED INDEX
- `content` TEXT
- `created_at` DATETIME(3)

## ai_reports

- `id` BIGINT UNSIGNED PK
- `resume_id` BIGINT UNSIGNED INDEX
- `user_id` BIGINT UNSIGNED INDEX
- `analysis` MEDIUMTEXT
- `created_at` DATETIME(3)

