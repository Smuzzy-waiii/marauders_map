-- name: AddSubmitAttempt :exec
INSERT INTO submits
    (lab, step, srn, is_correct, message, MACaddress)
VALUES
    (? ,? ,? ,? ,?, ?);

-- name: GetUserProgressForLab :one
SELECT step from submits
    WHERE lab = ? AND srn = ? AND is_correct = 1
ORDER BY step DESC LIMIT 1;

-- name: GetSubmissionsForLab :many
SELECT * from submits
    WHERE lab = ? AND id > ?;