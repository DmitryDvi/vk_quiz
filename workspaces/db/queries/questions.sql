-- name: CreateQuestion :one
INSERT INTO questions (quiz_id, order_index, question_type, question_text, image_url, answer_mode, points)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: GetQuestionsByQuizID :many
SELECT * FROM questions WHERE quiz_id = $1 ORDER BY order_index;

-- name: GetQuestionByID :one
SELECT * FROM questions WHERE id = $1;

-- name: UpdateQuestion :one
UPDATE questions SET
    question_type = $2,
    question_text = $3,
    image_url = $4,
    answer_mode = $5,
    points = $6
WHERE id = $1
RETURNING *;

-- name: DeleteQuestion :exec
DELETE FROM questions WHERE id = $1;

-- name: UpdateQuestionOrder :exec
UPDATE questions SET order_index = $2 WHERE id = $1;

-- name: GetMaxQuestionOrder :one
SELECT COALESCE(MAX(order_index), -1)::int AS max_order FROM questions WHERE quiz_id = $1;

-- name: CreateAnswerOption :one
INSERT INTO answer_options (question_id, option_text, is_correct, order_index)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetOptionsByQuestionID :many
SELECT * FROM answer_options WHERE question_id = $1 ORDER BY order_index;

-- name: DeleteOptionsByQuestionID :exec
DELETE FROM answer_options WHERE question_id = $1;
