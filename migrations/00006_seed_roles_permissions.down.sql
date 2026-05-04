-- Rollback: 00006_seed_roles_permissions

DELETE FROM role_permissions;
DELETE FROM permissions;
DELETE FROM roles;
