# How do two programs agree on the archive protocol?

_Lead:_ **Start two processes and inspect their first exchange.**

## Understand the mechanism

Lesson 30 called a function inside the assistant. Now the archive runs in another process, a running program with its own memory. The Model Context Protocol (MCP) defines how messages pass between a client requesting work and a server providing data or operations. This experiment needs no model.

```text
client  ── initialize ──────────────> archive
client  <── protocol, capabilities ── archive
client  ── notifications/initialized > archive
```

[Model Context Protocol · Go SDK](https://github.com/modelcontextprotocol/go-sdk)

## Predict the result

Go downloads dependencies on the first run. The client starts a second copy in serve mode. The stdio transport carries messages over standard input and output. Server diagnostics belong on the separate standard error stream. What can you predict without knowing the protocol version?

Working directory — `course/ai-engineer/lab/mcp`.

```sh
go run . caps
```

## Check your work

Find protocol and both flags, resources=true and tools=true. During initialization the parties agreed on a version and the server advertised two capabilities. Advertising resources does not grant access to any particular card. Record the flags and test this distinction in the next lesson.

![How do two programs agree on the archive protocol?](/static/course/ai-engineer/mcp.webp)

[Source code](/course/ai-engineer/source?lang=en&file=lab/mcp/main.go) · [Audio (MP3)](/static/course/ai-engineer/31-en.mp3)

Audio transcript — Start two processes and inspect their first exchange. Lesson 30 called a function inside the assistant. Now the archive runs in another process, a running program with its own memory. The Model Context Protocol (MCP) defines how messages pass between a client requesting work and a server providing data or operations. This experiment needs no model.
