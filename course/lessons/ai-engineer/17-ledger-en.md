# How can a single comma shift an entire table?

_Lead:_ **Read a bulletin with Go, import the same file twice and explain why three cards remain in the database.**

## Read one line as the program will
Start with the empty table from lesson 16. Open bulletin.csv below. **CSV** represents a table as text. The first row names four columns. A comma usually ends a field, but the comma in “Ask at reception, near the entrance.” belongs to the sentence. Quotes surrounding the field keep it together. The coordinates [1,1] need quotes for the same reason. Mark the boundaries in the archive,desk line. How many fields should a reader see? Four.
## Two readings of one file
Run these commands from the lesson 16 directory. In the first, < feeds the file into the Go program. It uses the standard encoding/csv package, checks the column names and remembers each pair of keys. Two identical keys in one delivery would leave the editor guessing which version to trust.

```sh
go run ../../cmd/ledger < bulletin.csv
docker compose exec -T db psql -U student -d archive -v ON_ERROR_STOP=1 -f /lab/17-ledger.sql
```

The archive/desk line in the Go output should contain the complete sentence. The second command runs the import script. The psql backslash-copy command reads the file into a **temporary table**, incoming, where the database can check it before copying it into permanent storage. HEADER MATCH checks column names and order. The temporary table enforces key uniqueness and vector dimensions. BEGIN and COMMIT enclose a **transaction**: all changes in the batch become permanent together. An error stops the client, and disconnecting discards its unfinished transaction.
## What should a retry do?
Repeat the second command. INSERT adds new keys; ON CONFLICT DO UPDATE gives an existing key the values from the file. This operation is called an **upsert**. Both times you should see archive/desk, archive/hours and pool/hours. Repeating the same input leaves the same contents, a property called **idempotence**. Make a separate copy of bulletin.csv, duplicate its final row and feed the copy only to the Go program. Expect duplicate address. Explain why retrying an entire import is allowed while two competing rows within one delivery are rejected.

![How can a single comma shift an entire table?](/static/course/ai-engineer/ledger.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=lab/catalog/17-ledger.sql) · [Experiment data](/course/ai-engineer/source?lang=en&file=lab/catalog/bulletin.csv) · [Go program](/course/ai-engineer/source?lang=en&file=cmd/ledger/main.go) · [Audio (MP3)](/static/course/ai-engineer/17-en.mp3)

Audio transcript — Quotes keep a comma inside a cell. A key tells an update from a new card. Count the cards after importing the same file twice.
