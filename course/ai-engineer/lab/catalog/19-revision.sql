BEGIN;
-- The complete new edition of archive contains a single passage.
-- Serialize catalog writers while replacing this document in the small lab.
LOCK TABLE passages IN SHARE ROW EXCLUSIVE MODE;
CREATE TEMP TABLE revision (LIKE passages INCLUDING ALL) ON COMMIT DROP;
INSERT INTO revision (doc_id, part_id, body, embedding)
VALUES ('archive', 'hours', 'The archive closes at six.', '[3,0]');

INSERT INTO passages (doc_id, part_id, body, embedding)
SELECT doc_id, part_id, body, embedding FROM revision
ON CONFLICT (doc_id, part_id) DO UPDATE
SET body = EXCLUDED.body,
    embedding = EXCLUDED.embedding;

DELETE FROM passages AS old
WHERE old.doc_id = 'archive'
  AND NOT EXISTS (
      SELECT 1 FROM revision AS fresh
      WHERE fresh.doc_id = old.doc_id AND fresh.part_id = old.part_id
  );

SELECT doc_id, part_id, body FROM passages ORDER BY doc_id, part_id;
COMMIT;
