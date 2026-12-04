-- +goose Up
CREATE EXTENSION btree_gist;

-- +goose Down
DROP EXTENSION btree_gist;
