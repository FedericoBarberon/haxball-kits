CREATE TABLE shirts (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 1 AND 24),
    angle INTEGER NOT NULL CHECK (angle BETWEEN 0 AND 359),
    text_color TEXT NOT NULL CHECK ((text_color COLLATE "C") ~ '^#[0-9a-f]{6}$'),
    colors JSONB NOT NULL CHECK (
        CASE
            WHEN jsonb_typeof(colors) = 'array' THEN jsonb_array_length(colors) BETWEEN 1 AND 3
            ELSE FALSE
        END
    ),
    created_at TIMESTAMPTZ NOT NULL,
    owner_token_hash TEXT NOT NULL CHECK (length(owner_token_hash) > 0)
);
