-- Migration: 00004_create_email_tokens
-- Description: Create email tokens table for verification and password reset

CREATE TYPE email_token_type AS ENUM ('VERIFY', 'RESET');

CREATE TABLE email_tokens (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    type email_token_type NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT email_tokens_hash_unique UNIQUE (token_hash)
);

CREATE INDEX idx_email_tokens_user_id ON email_tokens (user_id);
CREATE INDEX idx_email_tokens_token_hash ON email_tokens (token_hash);
CREATE INDEX idx_email_tokens_type ON email_tokens (type);
CREATE INDEX idx_email_tokens_expires_at ON email_tokens (expires_at);

CREATE INDEX idx_email_tokens_valid ON email_tokens (token_hash, type, expires_at) 
    WHERE used_at IS NULL;

COMMENT ON TABLE email_tokens IS 'Tokens for email verification and password reset';
COMMENT ON COLUMN email_tokens.token_hash IS 'SHA-256 hash of the token sent via email';
COMMENT ON COLUMN email_tokens.type IS 'Token purpose: VERIFY for email verification, RESET for password reset';
COMMENT ON COLUMN email_tokens.used_at IS 'When the token was used (NULL if unused)';
