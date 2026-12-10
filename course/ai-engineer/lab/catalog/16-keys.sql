CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS passages (
    doc_id text NOT NULL,
    part_id text NOT NULL,
    body text NOT NULL CHECK (length(trim(body)) > 0),
    embedding vector(2) NOT NULL,
    PRIMARY KEY (doc_id, part_id)
);
