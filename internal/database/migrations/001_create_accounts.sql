CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    username VARCHAR(24) NOT NULL,
    email VARCHAR(254) NOT NULL,
    password_hash TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_login_at TIMESTAMPTZ,


    CONSTRAINT accounts_username_length
        CHECK (char_length(username) BETWEEN 3 AND 24),

    CONSTRAINT accounts_username_trimmed
        CHECK (username =  btrim(username)),


    CONSTRAINT accounts_email_not_empty
        CHECK (btrim(email) <> '') 
);

CREATE UNIQUE INDEX accounts_username_unique
    ON accounts (LOWER(username));

CREATE UNIQUE INDEX accounts_email_unique
   ON accounts (LOWER(email));