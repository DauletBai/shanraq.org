# One archive, two readers. Who gets game six?

_Lead:_ **Check search and direct access for two distinct roles.**

## Understand the mechanism

A role groups permissions. Both lab roles can read game nine. Only the editor can read game six. A local launcher selects a role when creating each server for this experiment. This simulates two trusted sessions. A shared service would need to authenticate its readers.

## Predict the result

Make a two-by-two table with reader and editor as rows and search and direct read as columns. Predict the results first. Both users supply exactly the same search term.

Working directory — `course/ai-engineer/lab/mcp`.

```sh
go run . -role reader search six
go run . -role reader read archive://games/game-6
go run . -role editor search six
go run . -role editor read archive://games/game-6
```

## Check your work

The reader sees an empty list and a read error. The editor receives a URI and the card text. The server registers only permitted resources and searches that same collection. Submit the four results and a control experiment showing that both roles can read game-9.

![One archive, two readers. Who gets game six?](/static/course/ai-engineer/mcp.webp)

[Source code](/course/ai-engineer/source?lang=en&file=lab/mcp/main.go) · [Audio (MP3)](/static/course/ai-engineer/35-en.mp3)

Audio transcript — Check search and direct access for two distinct roles. A role groups permissions. Both lab roles can read game nine. Only the editor can read game six. A local launcher selects a role when creating each server for this experiment. This simulates two trusted sessions. A shared service would need to authenticate its readers.
