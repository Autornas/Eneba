-- +goose Up
-- pg_trgm powers typo-tolerant product search (similarity / word_similarity + GIN index).
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- +goose Down
DROP EXTENSION IF EXISTS pg_trgm;
