# When the right passage shares no words with the question

_Lead:_ **Catch a retrieval miss on three cards and keep a labelled example for the archive’s next experiment.**

## Take the editor’s seat
In lesson ten, moving a paragraph boundary helped one question and hurt another. Freeze three cards this time. The archive closes at noon. The pool opens on Sunday. The seminar begins at noon in Room B. Which card would you hand a reader who types “pool”? What about the terse query “records shut”, from someone seeking the archive’s closing time? Write the two IDs before running search.
## Test your prediction
Run these commands from `course/ai-engineer` with Go 1.27.5 or later. The offline experiment needs no model. The English strings are shared fixtures across all three course languages.
```sh
go run ./cmd/retrieval -q pool
go run ./cmd/retrieval -q 'records shut'
```
For now, read the `lexical` line. The program lowercases, splits at punctuation and counts **distinct** shared words. The first query returns `pool=1.0000`. The second has nothing after the colon. Neither records nor shut occurs in the archive card. A suitable passage exists and retrieval missed it.
## Try it yourself
Record the question, expected ID, first hit and literal evidence in two rows. Mark an empty list with a dash. Invent another query with no term overlap. Ask someone to pick the source without seeing your label. If two cards fit, narrow the question. Next we will see what a numerical representation can recover and what it can get wrong.

![Two drawers of archive cards](/static/course/ai-engineer/vocabulary.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=cmd/retrieval/main.go) · [Audio (MP3)](/static/course/ai-engineer/11-en.mp3)

Audio transcript — The bulletin says the archive closes at noon. A reader uses different words. Mark the passage that contains the evidence, then check whether word matching retrieves it.
