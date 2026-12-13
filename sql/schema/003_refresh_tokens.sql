-- +goose Up
CREATE TABLE refresh_tokens(
    token text NOT NULL,
    created_at timestamp NOT NULL,
    updated_at timestamp NOT NULL,
    user_id UUID NOT NULL,
    expires_at timestamp NOT NULL,
    revoked_at timestamp
);

-- +goose Down
DROP TABLE refresh_tokens;
