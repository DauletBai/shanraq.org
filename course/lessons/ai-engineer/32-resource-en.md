# How do you cite a card without a line number?

_Lead:_ **List the catalogue and read the ninth game by address.**

## Understand the mechanism

A resource is a named object whose contents a client can read. A URI identifies an object within a system. Here archive is the scheme chosen by the archive designer. The lab server handles these addresses directly.

## Predict the result

The first command asks for a catalogue. The second opens one object. Predict which command returns an address and which returns a sentence about a chess game.

Working directory — `course/ai-engineer/lab/mcp`.

```sh
go run . list
go run . read archive://games/game-9
```

## Check your work

The reader sees game-9. Reading returns the English body from archive.json. Change the final digit to 0 and observe the error. Submit the original URI, one sentence from the card and the result for the missing resource.

![How do you cite a card without a line number?](/static/course/ai-engineer/mcp.webp)

[Source code](/course/ai-engineer/source?lang=en&file=lab/mcp/main.go) · [Audio (MP3)](/static/course/ai-engineer/32-en.mp3)

Audio transcript — List the catalogue and read the ninth game by address. A resource is a named object whose contents a client can read. A URI identifies an object within a system. Here archive is the scheme chosen by the archive designer. The lab server handles these addresses directly.
