CREATE TABLE IF NOT EXISTS tasks
(
    id          BIGSERIAL PRIMARY KEY,
    created_at  TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT NOW(),
    title       TEXT                        NOT NULL,
    description TEXT                        NOT NULL DEFAULT '',
    status      TEXT                        NOT NULL DEFAULT 'new',
    priority    TEXT                        NOT NULL DEFAULT 'medium',
    due_date    TIMESTAMP(0) WITH TIME ZONE NOT NULL DEFAULT NOW(),
    assignee_id BIGINT                      NULL,
    creator_id  BIGINT                      NOT NULL,
    tags        TEXT[]                      NOT NULL,
    version     INTEGER                     NOT NULL DEFAULT 1
);