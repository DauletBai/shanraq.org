# Why does a closer card get a smaller number?

_Lead:_ **Store coordinates next to the evidence and work through all three PostgreSQL results by hand.**

## Move the Go experiment into the database
Run the import in lesson 17 first. In lesson 12 cosine measured agreement between directions: arrows pointing the same way score one. **pgvector** is a PostgreSQL extension that adds a vector data type and comparison operators. The vector(2) column accepts two coordinates per card. We reuse the hand-assigned coordinates. A deployed system would fill this column with outputs from one version of one model for both passages and queries, setting the dimension to match that model.
## Predict the winner
The query is [2,0] and archive/hours is [3,0]. Both point the same way. The <=> operator returns **cosine distance**, one minus cosine similarity. The distance here is zero. The archive/desk direction [1,1] gives a cosine of about 0.7071. The pool/hours direction [0,2] is at right angles to the query. Write the three distances in ascending order, then run:

```sh
docker compose exec -T db psql -U student -d archive -v ON_ERROR_STOP=1 -f /lab/18-storage.sql
```

Expect 0.0000, 0.2929 and 1.0000. SELECT chooses the fields, ORDER BY puts the results in order and round shortens the number for display. The ::numeric cast converts it to a number that can be rounded to a specified number of decimal places. The script sorts by the original distance and uses the two keys only to break ties.
## Separate the address from the evidence
Change the query vector to [0,2] in both places in your copy of the script. Predict the first result. It should now be the pool. What can the reader actually quote? The body column names an opening day but gives no ticket price. A distance of zero describes the vectors. It cannot establish every claim about the pool. Record the question, key, distance and quotation. Restore the original script. [pgvector distance operators](https://github.com/pgvector/pgvector#distances)

![Why does a closer card get a smaller number?](/static/course/ai-engineer/storage.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=lab/catalog/18-storage.sql) · [Audio (MP3)](/static/course/ai-engineer/18-en.mp3)

Audio transcript — Cosine distance is one minus cosine similarity. A smaller distance means more similar directions. Read the retrieved card to find the evidence.
