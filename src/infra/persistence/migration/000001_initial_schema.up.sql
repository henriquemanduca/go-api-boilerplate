CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    created_by BIGINT NOT NULL,
    modified_by BIGINT,
    deleted_by BIGINT,
    username VARCHAR(20) NOT NULL,
    first_name VARCHAR(15),
    last_name VARCHAR(25),
    mobile_number VARCHAR(11),
    email VARCHAR(64),
    password VARCHAR(64) NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    CONSTRAINT users_username_key UNIQUE (username),
    CONSTRAINT users_mobile_number_key UNIQUE (mobile_number),
    CONSTRAINT users_email_key UNIQUE (email)
);

CREATE TABLE roles (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    created_by BIGINT NOT NULL,
    modified_by BIGINT,
    deleted_by BIGINT,
    name VARCHAR(10) NOT NULL,
    CONSTRAINT roles_name_key UNIQUE (name)
);

CREATE TABLE user_roles (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    created_by BIGINT NOT NULL,
    modified_by BIGINT,
    deleted_by BIGINT,
    user_id BIGINT NOT NULL,
    role_id BIGINT NOT NULL,
    CONSTRAINT user_roles_user_id_fkey
        FOREIGN KEY (user_id) REFERENCES users (id)
        ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT user_roles_role_id_fkey
        FOREIGN KEY (role_id) REFERENCES roles (id)
        ON UPDATE NO ACTION ON DELETE NO ACTION,
    CONSTRAINT user_roles_user_id_role_id_key UNIQUE (user_id, role_id)
);

CREATE TABLE files (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    created_by BIGINT NOT NULL,
    modified_by BIGINT,
    deleted_by BIGINT,
    name VARCHAR(100) NOT NULL,
    directory VARCHAR(100) NOT NULL,
    description VARCHAR(500) NOT NULL,
    mime_type VARCHAR(20) NOT NULL
);

CREATE TABLE items (
    id BIGSERIAL PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL,
    modified_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    created_by BIGINT NOT NULL,
    modified_by BIGINT,
    deleted_by BIGINT,
    name VARCHAR(100) NOT NULL,
    description VARCHAR(500),
    enabled BOOLEAN NOT NULL DEFAULT TRUE
);
