# What should search return when it finds nothing?

_Lead:_ **Call a named tool and inspect its structured output.**

## Understand the mechanism

A tool is a server operation that accepts arguments. The archive_search tool takes term, a word to look for in English titles. The Go SDK derives the input schema from the query structure. The schema describes the field type. The handler also rejects text that is empty after trimming spaces.

## Predict the result

Predict the match count for each command. Both searches use the cards available to the reader. In the JSON response the uris field contains a list of matching addresses.

Working directory — `course/ai-engineer/lab/mcp`.

```sh
go run . search nine
go run . search twelve
```

## Check your work

The first list contains game-9. The second is empty because twelve matches no title. Try an empty quoted string to see a tool error. Submit all three outcomes and use read to open the one address you found.

![What should search return when it finds nothing?](/static/course/ai-engineer/mcp.webp)

[Source code](/course/ai-engineer/source?lang=en&file=lab/mcp/main.go) · [Audio (MP3)](/static/course/ai-engineer/33-en.mp3)

Audio transcript — Call a named tool and inspect its structured output. A tool is a server operation that accepts arguments. The archive_search tool takes term, a word to look for in English titles. The Go SDK derives the input schema from the query structure. The schema describes the field type. The handler also rejects text that is empty after trimming spaces.
