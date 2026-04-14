-- +goose Up
-- +goose StatementBegin
CREATE TABLE users (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vk_id           BIGINT UNIQUE,
    display_name    TEXT NOT NULL,
    avatar_url      TEXT,
    is_guest        BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE sessions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    expires_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE quizzes (
    id                       UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organizer_id             UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title                    TEXT NOT NULL,
    description              TEXT,
    category                 TEXT,
    time_per_question_sec    INT NOT NULL DEFAULT 30,
    reveal_duration_sec      INT NOT NULL DEFAULT 5,
    leaderboard_duration_sec INT NOT NULL DEFAULT 5,
    allow_guests             BOOLEAN NOT NULL DEFAULT true,
    created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_quizzes_organizer_id ON quizzes(organizer_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE questions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id         UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    order_index     INT NOT NULL,
    question_type   TEXT NOT NULL CHECK (question_type IN ('text', 'image')),
    question_text   TEXT NOT NULL,
    image_url       TEXT,
    answer_mode     TEXT NOT NULL CHECK (answer_mode IN ('single', 'multiple')),
    points          INT NOT NULL DEFAULT 1000,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_questions_quiz_id ON questions(quiz_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE answer_options (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id     UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    option_text     TEXT NOT NULL,
    is_correct      BOOLEAN NOT NULL DEFAULT false,
    order_index     INT NOT NULL
);
CREATE INDEX idx_answer_options_question_id ON answer_options(question_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE quiz_sessions (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_id                 UUID NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
    room_code               TEXT UNIQUE NOT NULL,
    status                  TEXT NOT NULL DEFAULT 'waiting' CHECK (status IN ('waiting', 'active', 'finished')),
    current_question_index  INT NOT NULL DEFAULT 0,
    started_at              TIMESTAMPTZ,
    finished_at             TIMESTAMPTZ,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_quiz_sessions_room_code ON quiz_sessions(room_code);
CREATE INDEX idx_quiz_sessions_quiz_id ON quiz_sessions(quiz_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE session_participants (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_session_id UUID NOT NULL REFERENCES quiz_sessions(id) ON DELETE CASCADE,
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    score           INT NOT NULL DEFAULT 0,
    joined_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(quiz_session_id, user_id)
);
CREATE INDEX idx_session_participants_session ON session_participants(quiz_session_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE participant_answers (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    quiz_session_id   UUID NOT NULL REFERENCES quiz_sessions(id) ON DELETE CASCADE,
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    question_id       UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
    selected_option_ids UUID[] NOT NULL,
    is_correct        BOOLEAN NOT NULL,
    points_awarded    INT NOT NULL DEFAULT 0,
    answered_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(quiz_session_id, user_id, question_id)
);
CREATE INDEX idx_participant_answers_session_question ON participant_answers(quiz_session_id, question_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS participant_answers;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS session_participants;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS quiz_sessions;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS answer_options;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS questions;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS quizzes;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS sessions;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TABLE IF EXISTS users;
-- +goose StatementEnd
