create table shared.users(
    id            uuid        primary key,
    email         text        NOT NULL CHECK (email = lower(email) AND length(email) <= 254),
    password_hash text        NOT NULL,
    full_name     text        NOT NULL CHECK (length(full_name) BETWEEN 1 AND 150),
    language      text        NOT NULL DEFAULT 'uz' CHECK (language IN ('uz', 'en', 'ru')),
    status        text        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'active', 'disabled')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    deleted_at    timestamptz
);


CREATE UNIQUE INDEX users_email_key ON shared.users (email) WHERE deleted_at IS NULL;
