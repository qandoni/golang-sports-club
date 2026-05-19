CREATE SCHEMA tasks;

CREATE TABLE tasks.tasks (
    id              SERIAL          PRIMARY KEY,
    version         BIGINT          NOT NULL DEFAULT 1,
    title           VARCHAR(100)    NOT NULL CHECK (char_length(title) BETWEEN 1 AND 100),
    description     VARCHAR(1000)   CHECK (char_length(description) BETWEEN 1 AND 1000),
    completed       BOOLEAN         NOT NULL,
    completed_at    TIMESTAMPTZ,
    author_user_id  INTEGER         NOT NULL
);