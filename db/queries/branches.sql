-- name: ListActiveBranches :many
SELECT id, code, name, branch_type
FROM branches
WHERE is_active
ORDER BY code;
