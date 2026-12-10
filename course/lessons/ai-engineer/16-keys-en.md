# Two desks publish opening hours. Which link survives an edit?

_Lead:_ **Give each passage a two-part address and predict which editorial changes preserve a reader’s reference.**

## Find the card without a computer
In lesson 15 you checked evidence. Imagine an editor bookmarking “the second row”. Someone adds a notice at the top. Where does the bookmark point now? A **passage** is a unit of a document, such as a schedule. An **identifier** is a value you can use to find the same object again. Call the archive archive, the pool pool and both schedules hours. The pair archive/hours survives a reordered table or a correction to the closing time. The slash is a convenient way to print the pair. The database stores two separate columns.
## Prepare your workspace once
You need Go 1.27.5, Git to fetch the files, and a running Docker installation with Compose. A **container** gives a program and its libraries their own environment. Compose reads an environment description from compose.yaml. For a first encounter, see the [Go course](/course/go?lang=en) and [Docker exercises](/course/cloud-devops?lang=en). If you have the project, open a terminal in course/ai-engineer/lab/catalog. Run every command in this block from that directory. For a fresh copy:

```sh
git clone --depth 1 --filter=blob:none --sparse https://github.com/DauletBai/shanraq.org.git shanraq-labs
cd shanraq-labs
git sparse-checkout set course/ai-engineer
cd course/ai-engineer/lab/catalog
```

Git takes the latest project snapshot and fetches the contents of the selected folder. cd changes the working directory. Docker downloads the database image on its first run, which needs internet access.
## Build an empty shelf
**PostgreSQL** stores related data in tables. A row represents one card and a column holds one property. **SQL** is the language used to ask the database to do work. Script 16 enables the vector extension and creates a table named passages. The body column holds text. The embedding column holds two coordinates; lesson 18 explores them. A **primary key** is a rule that makes a row uniquely identifiable. Our key is composite: two institutions may each have hours, but a pair may occur only once.

```sh
docker compose up -d --wait
docker compose exec -T db psql -U student -d archive -v ON_ERROR_STOP=1 -f /lab/16-keys.sql
```

Compose starts the database in the background and waits for it to be ready. exec runs psql, the PostgreSQL text client, inside the db service. -T runs without an interactive terminal. -U selects the lab user, -d selects the database and -f supplies the script inside the container. ON_ERROR_STOP stops the script on an error. If Docker is unavailable, start it and repeat both commands.

```sh
docker compose exec -T db psql -U student -d archive -c '\d passages'
```

-c sends one command. Locate PRIMARY KEY (doc_id, part_id). How many distinct rows can you store for archive/hours, pool/hours and archive/hours? Two. Keep the key when you rename a document. A reader who needs to cite the exact wording before an edit also needs a revision identifier.

![Two desks publish opening hours. Which link survives an edit?](/static/course/ai-engineer/keys.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=lab/catalog/16-keys.sql) · [Audio (MP3)](/static/course/ai-engineer/16-en.mp3)

Audio transcript — A passage address combines a document name and a section name. Editing the text preserves that address. A row number could point to a different card after sorting.
