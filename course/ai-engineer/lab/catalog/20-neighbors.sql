-- This temporary collection disappears when the psql session closes.
CREATE TEMP TABLE probe (id integer PRIMARY KEY, embedding vector(2));
INSERT INTO probe
SELECT n, ARRAY[cos(n * 2 * pi() / 4096), sin(n * 2 * pi() / 4096)]::vector
FROM generate_series(1, 4096) AS n;
ANALYZE probe;

CREATE TEMP TABLE exact AS
SELECT id FROM probe ORDER BY embedding <=> '[0.6,0.8]' LIMIT 5;
EXPLAIN (ANALYZE, BUFFERS)
SELECT id FROM probe ORDER BY embedding <=> '[0.6,0.8]' LIMIT 5;

CREATE INDEX probe_hnsw ON probe USING hnsw (embedding vector_cosine_ops);
ANALYZE probe;
EXPLAIN (ANALYZE, BUFFERS)
SELECT id FROM probe ORDER BY embedding <=> '[0.6,0.8]' LIMIT 5;
CREATE TEMP TABLE approximate AS
SELECT id FROM probe ORDER BY embedding <=> '[0.6,0.8]' LIMIT 5;

SELECT count(*) AS shared, count(*) / 5.0 AS recall_at_5
FROM exact JOIN approximate USING (id);
