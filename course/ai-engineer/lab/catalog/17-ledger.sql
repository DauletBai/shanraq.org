BEGIN;
CREATE TEMP TABLE incoming (LIKE passages INCLUDING ALL) ON COMMIT DROP;
\copy incoming FROM '/lab/bulletin.csv' WITH (FORMAT csv, HEADER MATCH)

INSERT INTO passages (doc_id, part_id, body, embedding)
SELECT doc_id, part_id, body, embedding
FROM incoming
ON CONFLICT (doc_id, part_id) DO UPDATE
SET body = EXCLUDED.body,
    embedding = EXCLUDED.embedding;

SELECT doc_id, part_id FROM passages ORDER BY doc_id, part_id;
COMMIT;
