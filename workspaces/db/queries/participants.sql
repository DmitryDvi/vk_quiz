-- name: AddParticipant :one
INSERT INTO session_participants (quiz_session_id, user_id)
VALUES ($1, $2)
ON CONFLICT (quiz_session_id, user_id) DO UPDATE SET joined_at = session_participants.joined_at
RETURNING *;

-- name: RemoveParticipant :exec
DELETE FROM session_participants WHERE quiz_session_id = $1 AND user_id = $2;

-- name: GetParticipants :many
SELECT sp.*, u.display_name, u.avatar_url
FROM session_participants sp
JOIN users u ON sp.user_id = u.id
WHERE sp.quiz_session_id = $1
ORDER BY sp.score DESC, sp.joined_at;

-- name: GetParticipant :one
SELECT * FROM session_participants WHERE quiz_session_id = $1 AND user_id = $2;

-- name: UpdateParticipantScore :exec
UPDATE session_participants SET score = score + $3 WHERE quiz_session_id = $1 AND user_id = $2;

-- name: GetLeaderboard :many
SELECT sp.user_id, u.display_name, u.avatar_url, sp.score,
    ROW_NUMBER() OVER (ORDER BY sp.score DESC, sp.joined_at) AS rank
FROM session_participants sp
JOIN users u ON sp.user_id = u.id
WHERE sp.quiz_session_id = $1
ORDER BY sp.score DESC, sp.joined_at;

-- name: RecordAnswer :one
INSERT INTO participant_answers (quiz_session_id, user_id, question_id, selected_option_ids, is_correct, points_awarded)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: HasAnswered :one
SELECT EXISTS(
    SELECT 1 FROM participant_answers
    WHERE quiz_session_id = $1 AND user_id = $2 AND question_id = $3
) AS answered;

-- name: GetParticipantAnswer :one
SELECT selected_option_ids FROM participant_answers
WHERE quiz_session_id = $1 AND user_id = $2 AND question_id = $3;

-- name: GetAnswerStats :many
SELECT unnest(selected_option_ids) AS option_id, COUNT(*)::int AS count
FROM participant_answers
WHERE quiz_session_id = $1 AND question_id = $2
GROUP BY option_id;

-- name: GetSessionResults :many
SELECT sp.user_id, u.display_name, u.avatar_url, sp.score,
    ROW_NUMBER() OVER (ORDER BY sp.score DESC, sp.joined_at) AS rank,
    (SELECT COUNT(*) FROM participant_answers pa WHERE pa.quiz_session_id = sp.quiz_session_id AND pa.user_id = sp.user_id AND pa.is_correct)::int AS correct_answers
FROM session_participants sp
JOIN users u ON sp.user_id = u.id
WHERE sp.quiz_session_id = $1
ORDER BY sp.score DESC, sp.joined_at;
