CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(25) NOT NULL,
    public_key TEXT UNIQUE NOT NULL, -- SSH public key
    last_seen TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,

    UNIQUE (username, public_key)
);

-- TODO: Consider using fingerprint (hash of public_key) in the future so lookups are
-- faster. This change would modify the logic of every serverside and clientside agent that 
-- expects PK to match users
