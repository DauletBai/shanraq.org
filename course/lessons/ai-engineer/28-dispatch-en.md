# How does the assistant choose an action before it knows the answer?

_Lead:_ **Separate a model’s proposal from the operation the Go program can execute.**

## Replay a route before connecting the model

A **planner** proposes an action from a reader’s question. A **dispatcher** connects an allowed action name to the function that performs it. You can debug the dispatcher by replaying a known proposal even when the model would phrase it differently next time. Work in course/ai-engineer.

```sh
go run . -lang en agent <<'END'
search nine
open 1
search lactose
open 1
END
```

Here search builds its proposal locally. The first open prints a sentence about a draw and its source address. The search for lactose returns no records. The second open 1 produces STOP because the previous result list has been replaced. Which source supports an answer about the game? Compare the question with the document you opened.

## Let a model propose the search

With Ollama the application includes tools in a request to /api/chat. The reply’s tool_calls field carries the proposed operations. Our lab accepts one search proposal from a completed reply. Plain text, multiple calls and an unknown name each stop this attempt. First try a repeatable test with recorded example replies; it needs no running model.

```sh
go test -v -run TestArchivePlanner .
```

If the local Ollama service from lesson 23 is running with qwen2.5:3b, try the same route with a model:

```sh
go run . -lang en agent <<'END'
plan How did game nine end?
state
END
```

The model chooses the search terms, so hits may differ. Open the source before treating it as evidence. If the model gives an eloquent answer but the archive stays empty, first check whether it sent a completed tool call. Compare the request with [Ollama’s tool-calling example](https://docs.ollama.com/capabilities/tool-calling).

**Follow one request:** reader question → model proposal → name and argument checks in Go → search in the selected archive → source list. A rejected proposal stops before the search.

![How does the assistant choose an action before it knows the answer?](/static/course/ai-engineer/dispatch.webp)

[Assistant code](/course/ai-engineer/source?lang=en&file=agent.go) · [Tests](/course/ai-engineer/source?lang=en&file=agent_test.go) · [Audio (MP3)](/static/course/ai-engineer/28-en.mp3)

Audio transcript — The planner proposes a search. The dispatcher checks the operation. When a search finds no documents, the assistant has a reason to stop instead of guessing.
