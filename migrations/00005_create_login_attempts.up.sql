-- Migration: 00005_create_login_attempts
-- Description: Create login attempts table for rate limiting and brute force protection

CREATE TYPE attempt_identifier_type AS ENUM ('IP', 'EMAIL');

CREATE TABLE login_attempts (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    identifier VARCHAR(255) NOT NULL,
    identifier_type attempt_identifier_type NOT NULL,
    attempt_count INTEGER DEFAULT 1,
    last_attempt_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    blocked_until TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    
    CONSTRAINT login_attempts_identifier_type_unique UNIQUE (identifier, identifier_type)
);

CREATE INDEX idx_login_attempts_identifier ON login_attempts (identifier, identifier_type);
CREATE INDEX idx_login_attempts_blocked_until ON login_attempts (blocked_until) 
    WHERE blocked_until IS NOT NULL;
CREATE INDEX idx_login_attempts_last_attempt ON login_attempts (last_attempt_at);

CREATE TRIGGER update_login_attempts_updated_at
    BEFORE UPDATE ON login_attempts
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

COMMENT ON TABLE login_attempts IS 'Track failed login attempts for rate limiting';
COMMENT ON COLUMN login_attempts.identifier IS 'IP address or email being tracked';
COMMENT ON COLUMN login_attempts.identifier_type IS 'Type of identifier: IP or EMAIL';
COMMENT ON COLUMN login_attempts.blocked_until IS 'When the block expires (NULL if not blocked)';
