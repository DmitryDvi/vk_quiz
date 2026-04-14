-- name: CreateQuizSession :one
INSERT INTO quiz_sessions (quiz_id, room_code)
VALUES ($1, $2)
RETURNING *;

-- name: GetQuizSessionByID :one
SELECT * FROM quiz_sessions WHERE id = $1;

-- name: GetQuizSessionWithOrganizer :one
SELECT qs.*, q.organizer_id, q.allow_guests
FROM quiz_sessions qs
JOIN quizzes q ON qs.quiz_id = q.id
WHERE qs.id = $1;

-- name: GetQuizSessionByRoomCode :one
SELECT * FROM quiz_sessions WHERE room_code = $1;

-- name: LookupSession :one
SELECT qs.id, qs.room_code, qs.status, q.title AS quiz_title, q.allow_guests,
    (SELECT COUNT(*) FROM session_participants sp WHERE sp.quiz_session_id = qs.id)::int AS player_count
FROM quiz_sessions qs
JOIN quizzes q ON qs.quiz_id = q.id
WHERE qs.room_code = $1;

-- name: UpdateQuizSessionStatus :exec
UPDATE quiz_sessions SET status = $2, started_at = CASE WHEN $2 = 'active' THEN now() ELSE started_at END, finished_at = CASE WHEN $2 = 'finished' THEN now() ELSE finished_at END WHERE id = $1;

-- name: UpdateQuizSessionQuestionIndex :exec
UPDATE quiz_sessions SET current_question_index = $2 WHERE id = $1;

-- name: RoomCodeExists :one
SELECT EXISTS(SELECT 1 FROM quiz_sessions WHERE room_code = $1 AND status != 'finished') AS exists;
