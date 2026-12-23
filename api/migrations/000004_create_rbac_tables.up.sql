create table shared.roles(
    id bigserial primary key,
    name varchar(50) not null,
    title       jsonb       NOT NULL DEFAULT '{}'::jsonb,
    description jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at  timestamptz NOT NULL DEFAULT now(),
    updated_at  timestamptz NOT NULL DEFAULT now()
);

create table shared.permissions(
    id bigserial primary key,
    resource    varchar(100) NOT NULL,
    action      varchar(50)  NOT NULL,
    description text,
    created_at  timestamptz  NOT NULL DEFAULT now(),
    UNIQUE (resource, action)
);

CREATE TABLE shared.role_permissions (
      role_id       bigint REFERENCES shared.roles (id) ON DELETE CASCADE,
      permission_id bigint REFERENCES shared.permissions (id) ON DELETE CASCADE,
      PRIMARY KEY (role_id, permission_id)
);

CREATE TABLE shared.user_roles (
      user_id uuid   REFERENCES shared.users (id) ON DELETE CASCADE,
      role_id bigint REFERENCES shared.roles (id) ON DELETE CASCADE,
      PRIMARY KEY (user_id, role_id)
);

CREATE INDEX idx_user_roles_role_id ON shared.user_roles (role_id);