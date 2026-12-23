DROP TRIGGER IF EXISTS trigger_assign_default_role ON shared.users;
DROP FUNCTION IF EXISTS shared.assign_default_role();

DELETE FROM shared.user_roles;
DELETE FROM shared.role_permissions;
DELETE FROM shared.permissions;
DELETE FROM shared.roles;