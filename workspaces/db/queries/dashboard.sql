-- name: GetMyQuizzesWithStats :many
SELECT q.*,
    (SELECT COUNT(*) FROM questions qs WHERE qs.quiz_id = q.id)::int AS question_count,
    (SELECT COUNT(*) FROM quiz_sessions s WHERE s.quiz_id = q.id)::int AS session_count
FROM quizzes q
WHERE q.organizer_id = $1
ORDER BY q.created_at DESC;

-- name: GetParticipationHistory :many
SELECT qs.id AS session_id, q.title AS quiz_title, sp.score, sp.joined_at,
    qs.finished_at,
    (SELECT COUNT(*) FROM session_participants sp2 WHERE sp2.quiz_session_id = qs.id)::int AS player_count,
    (SELECT COUNT(*) FROM session_participants sp3
     WHERE sp3.quiz_session_id = qs.id
       AND (sp3.score > sp.score OR (sp3.score = sp.score AND sp3.joined_at < sp.joined_at)))::int + 1 AS rank
FROM session_participants sp
JOIN quiz_sessions qs ON sp.quiz_session_id = qs.id
JOIN quizzes q ON qs.quiz_id = q.id
WHERE sp.user_id = $1 AND qs.status = 'finished'
ORDER BY qs.finished_at DESC;

-- name: GetMyActiveSessions :many
SELECT qs.id, qs.room_code, qs.status, qs.created_at,
    q.title AS quiz_title,
    (SELECT COUNT(*) FROM session_participants sp WHERE sp.quiz_session_id = qs.id)::int AS player_count
FROM quiz_sessions qs
JOIN quizzes q ON qs.quiz_id = q.id
WHERE q.organizer_id = $1 AND qs.status IN ('waiting', 'active', 'finished')
ORDER BY (qs.status = 'finished')::int, qs.created_at DESC;
