-- name: ListUserPlugins :many
SELECT plugin_id, installed
FROM user_plugins
WHERE user_id = $1;

-- name: SetUserPlugin :exec
INSERT INTO user_plugins (user_id, plugin_id, installed, updated_at)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, plugin_id) DO UPDATE SET installed = EXCLUDED.installed, updated_at = EXCLUDED.updated_at;

-- name: DeleteUserPlugins :execrows
DELETE FROM user_plugins
WHERE user_id = $1;
