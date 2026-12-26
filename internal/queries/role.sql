-- name: GetRoleByName :one
SELECT * FROM roles WHERE name = $1;

-- name: CreateRole :one
INSERT INTO roles (name, is_default, description)
VALUES ($1, $2, $3)
    RETURNING *;

-- name: GetPermissionByName :one
SELECT * FROM permissions WHERE name = $1;

-- name: CreatePermission :one
INSERT INTO permissions (name, description)
VALUES ($1, $2)
    RETURNING *;

-- name: AssignPermissionToRole :exec
INSERT INTO role_permissions (role_id, permission_id)
VALUES ($1, $2)
    ON CONFLICT DO NOTHING;

-- name: ListUserPermissions :many
-- The names of the permissions the user's role has. A deleted user has none.
SELECT p.name
FROM users u
JOIN role_permissions rp ON rp.role_id = u.role_id
JOIN permissions p ON p.id = rp.permission_id
WHERE u.id = sqlc.arg(user_id)
  AND u.deleted_at IS NULL
ORDER BY p.name;
