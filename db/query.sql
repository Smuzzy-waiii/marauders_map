-- name: AddSubmitAttempt :exec
INSERT INTO submits
    (lab, step, srn, is_correct, message, MACaddress)
VALUES
    (? ,? ,? ,? ,?, ?);

-- name: GetUserProgressForLab :one
SELECT step from submits
    WHERE lab = ? AND srn = ?
ORDER BY step DESC LIMIT 1;
