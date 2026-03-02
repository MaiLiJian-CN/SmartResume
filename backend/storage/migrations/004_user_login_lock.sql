USE smart_resume;

SET @schema := 'smart_resume';

-- Add login_fail_count column if missing.
SELECT COUNT(*) INTO @has_fail
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'users' AND COLUMN_NAME = 'login_fail_count';
SET @sql := IF(@has_fail = 0,
  'ALTER TABLE users ADD COLUMN login_fail_count TINYINT UNSIGNED NOT NULL DEFAULT 0 AFTER nickname',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Add locked_until column if missing.
SELECT COUNT(*) INTO @has_locked
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'users' AND COLUMN_NAME = 'locked_until';
SET @sql := IF(@has_locked = 0,
  'ALTER TABLE users ADD COLUMN locked_until DATETIME NULL AFTER login_fail_count',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Add updated_at column if missing.
SELECT COUNT(*) INTO @has_updated_at
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'users' AND COLUMN_NAME = 'updated_at';
SET @sql := IF(@has_updated_at = 0,
  'ALTER TABLE users ADD COLUMN updated_at DATETIME NULL AFTER created_at',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Ensure index on locked_until exists.
SELECT COUNT(*) INTO @has_idx
FROM information_schema.STATISTICS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'users' AND INDEX_NAME = 'idx_users_locked_until';
SET @sql := IF(@has_idx = 0,
  'CREATE INDEX idx_users_locked_until ON users(locked_until)',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

