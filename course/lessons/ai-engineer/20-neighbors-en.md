# How many neighbors did the fast search miss?

_Lead:_ **Compare two searches on identical vectors and submit measured time alongside the fraction of matches.**

## Define the reference
Use the lab database with the extension from lesson 16. **Nearest neighbors** are cards with the smallest distance from a query vector. **Exact search** computes the distance to every card and keeps the first k, where k is the count requested. An **index** is an extra structure the database builds to speed up retrieval. HNSW (Hierarchical Navigable Small World) connects nearby vectors in a layered graph. A graph consists of points and links. Upper layers offer longer hops; lower layers refine the neighborhood. A traversal inspects a subset and can miss a true neighbor. This makes the search approximate.
## Run a paired experiment
The script creates a temporary probe table with 4,096 points on a circle. Sine and cosine simply produce two coordinates for each direction. Both attempts use query [0.6,0.8] and request five results. Save the exact five before building an index; then build HNSW for cosine distance and query again. The test points disappear when the session closes. Your archive cards remain.

```sh
docker compose exec -T db psql -U student -d archive -v ON_ERROR_STOP=1 -f /lab/20-neighbors.sql
```

EXPLAIN shows the **plan**, the route the database chooses to reach the data. ANALYZE inside EXPLAIN executes the query and measures its time. The separate ANALYZE probe command refreshes table statistics used to choose a plan. BUFFERS reports accesses to data pages already held in memory or read in. Look for Seq Scan (a table scan) in the first plan and Index Scan with probe_hnsw in the second. If the second also says Seq Scan, record that the database chose a full scan. Those timings cannot establish a difference between two algorithms.
## Hand in a reproducible result
**Recall@5** counts the identifiers shared by both sets of five and divides by five. Four matches give 4/5 = 0.8. This measures agreement with exact vector search. Use the lesson 15 questions to assess whether a quotation answers a reader. Record both plan types, both Execution Time values in milliseconds, shared and recall_at_5. Repeat three times; take the middle of the three sorted times (the median) for each method. These timings exclude building the index. A full scan can win on a small table. Finally change the query vector in all four queries and check whether your conclusion holds. [pgvector indexing guide](https://github.com/pgvector/pgvector#indexing)

![How many neighbors did the fast search miss?](/static/course/ai-engineer/neighbors.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=lab/catalog/20-neighbors.sql) · [Audio (MP3)](/static/course/ai-engineer/20-en.mp3)

Audio transcript — Exact search supplies the reference five. Compare the index’s five neighbors with that set and record the time separately. Neighbor recall and answer quality measure different things.
