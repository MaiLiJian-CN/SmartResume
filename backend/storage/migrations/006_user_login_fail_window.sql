USE smart_resume;

SET @schema := 'smart_resume';

-- Add last_login_fail_at column if missing.
SELECT COUNT(*) INTO @has_last_fail
FROM information_schema.COLUMNS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'users' AND COLUMN_NAME = 'last_login_fail_at';
SET @sql := IF(@has_last_fail = 0,
  'ALTER TABLE users ADD COLUMN last_login_fail_at DATETIME(3) NULL AFTER login_fail_count',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

-- Ensure index on last_login_fail_at exists.
SELECT COUNT(*) INTO @has_idx
FROM information_schema.STATISTICS
WHERE TABLE_SCHEMA = @schema AND TABLE_NAME = 'users' AND INDEX_NAME = 'idx_users_last_login_fail_at';
SET @sql := IF(@has_idx = 0,
  'CREATE INDEX idx_users_last_login_fail_at ON users(last_login_fail_at)',
  'SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

