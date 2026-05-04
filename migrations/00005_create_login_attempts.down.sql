-- Rollback: 00005_create_login_attempts

DROP TRIGGER IF EXISTS update_login_attempts_updated_at ON login_attempts;
DROP TABLE IF EXISTS login_attempts;
DROP TYPE IF EXISTS attempt_identifier_type;
