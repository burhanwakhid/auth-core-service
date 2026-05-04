-- Migration: 00006_seed_roles_permissions
-- Description: Seed default roles and permissions

-- Insert default roles
INSERT INTO roles (name, description, is_default) VALUES
    ('USER', 'Standard user with basic permissions', TRUE),
    ('ADMIN', 'Administrator with full access', FALSE);

-- Insert permissions
INSERT INTO permissions (name, description, resource, action) VALUES
    -- User permissions
    ('USER_READ', 'Read user profile', 'USER', 'READ'),
    ('USER_WRITE', 'Update user profile', 'USER', 'WRITE'),
    ('USER_DELETE', 'Delete user account', 'USER', 'DELETE'),
    
    -- Admin permissions
    ('ADMIN_ACCESS', 'Access admin panel', 'ADMIN', 'ACCESS'),
    ('ADMIN_USER_READ', 'Read any user data', 'ADMIN', 'USER_READ'),
    ('ADMIN_USER_WRITE', 'Modify any user data', 'ADMIN', 'USER_WRITE'),
    ('ADMIN_USER_DELETE', 'Delete any user', 'ADMIN', 'USER_DELETE'),
    ('ADMIN_ROLE_MANAGE', 'Manage roles and permissions', 'ADMIN', 'ROLE_MANAGE'),
    
    -- Session permissions
    ('SESSION_READ', 'View own sessions', 'SESSION', 'READ'),
    ('SESSION_REVOKE', 'Revoke own sessions', 'SESSION', 'REVOKE');

-- Assign permissions to USER role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.name = 'USER' 
  AND p.name IN ('USER_READ', 'USER_WRITE', 'SESSION_READ', 'SESSION_REVOKE');

-- Assign ALL permissions to ADMIN role
INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r, permissions p
WHERE r.name = 'ADMIN';
