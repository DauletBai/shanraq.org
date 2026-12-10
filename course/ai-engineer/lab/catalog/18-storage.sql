SELECT doc_id, part_id, body,
       round((embedding <=> '[2,0]')::numeric, 4) AS distance
FROM passages
ORDER BY embedding <=> '[2,0]', doc_id, part_id;
