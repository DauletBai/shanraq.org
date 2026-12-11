# How long should a client wait for the archive?

_Lead:_ **Give an operation a deadline and distinguish cancellation from an empty result.**

## Understand the mechanism

A deadline is the point when the client stops waiting. A Go context carries cancellation signals. The lab starts its deadline after establishing the connection. The server adds a fixed 200 millisecond delay so that you can reproduce an interruption.

## Predict the result

One second is a thousand milliseconds. Compare the server delay with both deadlines before running the same search twice.

Working directory — `course/ai-engineer/lab/mcp`.

```sh
go run . -timeout 20ms search nine
go run . -timeout 2s search nine
```

## Check your work

The short call reports a deadline error. The long call returns game-9. The handler watches ctx.Done() so it can stop waiting. A client error alone cannot tell you exactly when server work stopped. Record both outcomes and explain why a cancelled query must never be presented as zero matches.

![How long should a client wait for the archive?](/static/course/ai-engineer/mcp.webp)

[Source code](/course/ai-engineer/source?lang=en&file=lab/mcp/main.go) · [Audio (MP3)](/static/course/ai-engineer/34-en.mp3)

Audio transcript — Give an operation a deadline and distinguish cancellation from an empty result. A deadline is the point when the client stops waiting. A Go context carries cancellation signals. The lab starts its deadline after establishing the connection. The server adds a fixed 200 millisecond delay so that you can reproduce an interruption.
