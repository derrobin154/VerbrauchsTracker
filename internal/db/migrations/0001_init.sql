CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username      text        NOT NULL,
    display_name  text        NOT NULL DEFAULT '',
    email         text        NOT NULL DEFAULT '',
    password_hash text        NOT NULL DEFAULT '',
    role          text        NOT NULL CHECK (role IN ('admin', 'user')),
    active        boolean     NOT NULL DEFAULT true,
    oidc_issuer   text,
    oidc_subject  text,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_login_at timestamptz,
    UNIQUE (oidc_issuer, oidc_subject)
);
CREATE UNIQUE INDEX users_username_key ON users (lower(username));
CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE email <> '';

CREATE TABLE sessions (
    token_hash bytea       PRIMARY KEY,
    user_id    bigint      NOT NULL REFERENCES users ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL
);
CREATE INDEX sessions_user_idx ON sessions (user_id);

CREATE TABLE api_keys (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      bigint      NOT NULL REFERENCES users ON DELETE CASCADE,
    name         text        NOT NULL,
    prefix       text        NOT NULL,
    key_hash     bytea       NOT NULL UNIQUE,
    scope        text        NOT NULL CHECK (scope IN ('read', 'write')),
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz,
    last_used_at timestamptz
);
CREATE INDEX api_keys_user_idx ON api_keys (user_id);

CREATE TABLE meters (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name         text        NOT NULL,
    kind         text        NOT NULL,
    unit         text        NOT NULL,
    serial       text        NOT NULL DEFAULT '',
    location     text        NOT NULL DEFAULT '',
    reading_interval text    NOT NULL CHECK (reading_interval IN ('weekly', 'monthly', 'quarterly', 'yearly')),
    archived     boolean     NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE readings (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    meter_id   bigint         NOT NULL REFERENCES meters ON DELETE CASCADE,
    read_on    date           NOT NULL,
    value      numeric(16, 4) NOT NULL CHECK (value >= 0),
    -- Set when the meter was exchanged on this day: value is the final reading
    -- of the old meter, new_start the first reading of the new one.
    new_start  numeric(16, 4) CHECK (new_start >= 0),
    note       text           NOT NULL DEFAULT '',
    created_by bigint         REFERENCES users ON DELETE SET NULL,
    created_at timestamptz    NOT NULL DEFAULT now(),
    UNIQUE (meter_id, read_on)
);

CREATE TABLE photos (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    reading_id bigint      NOT NULL REFERENCES readings ON DELETE CASCADE,
    file       text        NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX photos_reading_idx ON photos (reading_id);

CREATE TABLE settings (
    key   text  PRIMARY KEY,
    value jsonb NOT NULL
);
