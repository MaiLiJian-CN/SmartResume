USE smart_resume;

SET @schema := 'smart_resume';

-- Add schema_version column if missing (MySQL doesn't support ADD COLUMN IF NOT EXISTS).
SELECT COUNT(*) INTO @has_schema_version
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'resumes' AND COLUMN_NAME = 'schema_version';
SET @sql := IF(@has_schema_version = 0,
  'ALTER TABLE resumes ADD COLUMN schema_version TINYINT UNSIGNED NOT NULL DEFAULT 2 AFTER title',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Add template_id column if missing.
SELECT COUNT(*) INTO @has_template_id
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'resumes' AND COLUMN_NAME = 'template_id';
SET @sql := IF(@has_template_id = 0,
  'ALTER TABLE resumes ADD COLUMN template_id VARCHAR(64) NOT NULL DEFAULT \"\" AFTER schema_version',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
