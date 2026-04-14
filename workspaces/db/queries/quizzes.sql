-- name: CreateQuiz :one
INSERT INTO quizzes (organizer_id, title, description, category, time_per_question_sec, reveal_duration_sec, leaderboard_duration_sec, allow_guests)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: GetQuizByID :one
SELECT * FROM quizzes WHERE id = $1;

-- name: ListQuizzesByOrganizer :many
SELECT * FROM quizzes WHERE organizer_id = $1 ORDER BY created_at DESC;

-- name: UpdateQuiz :one
UPDATE quizzes SET
    title = $2,
    description = $3,
    category = $4,
    time_per_question_sec = $5,
    reveal_duration_sec = $6,
    leaderboard_duration_sec = $7,
    allow_guests = $8,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteQuiz :exec
DELETE FROM quizzes WHERE id = $1;
