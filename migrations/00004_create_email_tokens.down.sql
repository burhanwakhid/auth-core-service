-- Rollback: 00004_create_email_tokens

DROP TABLE IF EXISTS email_tokens;
DROP TYPE IF EXISTS email_token_type;
