# Is the archive closed on Sunday? How one article suggests a false answer

_Lead:_ **Split a bulletin into paragraphs and discover how two genuine word matches can make a missing answer look available.**

## One bulletin, four notices

In lesson eight you inspected the evidence sent to a model. Now change the unit of retrieval. A chunk is a piece of a document that can be retrieved on its own. Here a blank line marks its boundary. Use Go and the project directory from the previous lesson. Once Go is installed, these experiments need neither a model nor an internet connection.

Open the [practice bulletin](/course/ai-engineer/source?lang=en&file=lab/bulletin.json). It is a fictional source. The archive closes at noon. The pool opens on Sunday. The seminar begins at noon. It takes place in Room B. Each sentence has its own paragraph. A reader asks whether the **archive** is open on **Sunday**. The search query is `archive Sunday`. Before running anything, underline the paragraph that links the two words.

## Test your prediction

Run both commands from `course/ai-engineer`. A threshold of two requires two distinct query terms to match. The title also contributes to the score.

```sh
go run . -data lab/bulletin.json -lang en -min-score 2 search 'archive Sunday'
go run . -data lab/bulletin.json -lang en -min-score 2 -paragraphs search 'archive Sunday'
```

The first command prints `2 bulletin`. It found a candidate to inspect: Sunday appears in the notice about the pool. The second command succeeds with empty output. Paragraphs one and two each scored one and neither passed. No model was called. Empty results do not establish that the archive closes on Sundays.

## Follow the evidence through the split

In [passages.go](/course/ai-engineer/source?lang=en&file=passages.go) the following lines run once for each non-empty passage. They copy the language, title, URL and article identifier. Only the text available to quote changes.

```go
passage := doc
passage.Body = body
passages = append(passages, passage)
```

A single line break inside a paragraph stays in the text. That matters for exact quotation checks. Run `go test -run TestParagraphsPreserveEvidence -v`. The test checks line endings, the order of equally ranked passages and an attempt to select paragraph one but quote paragraph two.

## Try it yourself

Repeat the commands with `archive noon`. Record both outputs and copy the sentence that supports the answer. In a copy of the JSON, replace the blank line between the first two paragraphs with a single line break. Explain why the Sunday query now passes again. Submit the query, the two scores and either the evidence sentence or a description of the missing fact.

![An archive page and three separate paragraphs on an editor’s desk.](/static/course/ai-engineer/passages.webp)

[Audio (MP3)](/static/course/ai-engineer/9-en.mp3)

Audio transcript — The archive closes at noon. The pool opens on Sunday. Both words occur in the article, but the archive's Sunday hours are unknown. See what changes when evidence has to fit in one paragraph.
