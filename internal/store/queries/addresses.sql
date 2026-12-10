-- name: CreateAddress :one
INSERT INTO address (id, name, type, job_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListAddressesByJob :many
SELECT * FROM address
WHERE job_id = $1
ORDER BY type, name;

-- name: SetJobAddresses :one
UPDATE job
SET target_addrs = $2, replace_addrs = $3
WHERE id = $1
RETURNING *;
