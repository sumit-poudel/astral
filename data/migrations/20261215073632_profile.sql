-- +goose Up
ALTER TABLE users
  ADD COLUMN handle text,
  ADD COLUMN bio    text NOT NULL DEFAULT '';

UPDATE users SET handle = uid::text;

ALTER TABLE users
  ALTER COLUMN handle SET NOT NULL,
  ADD CONSTRAINT uq_users_handle UNIQUE (handle);

-- +goose Down
ALTER TABLE users
  DROP CONSTRAINT uq_users_handle,
  DROP COLUMN bio,
  DROP COLUMN handle;
