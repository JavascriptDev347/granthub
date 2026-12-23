ALTER TABLE shared.roles
    ADD CONSTRAINT roles_name_key UNIQUE (name);