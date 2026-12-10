# Which record does “open the first one” refer to now?

_Lead:_ **Watch the meaning of a result number change during a conversation.**

## Two lists, one number

**Session state** is the data a program carries between commands from one reader. Here it holds the latest hits, the open document, a pending bookmark, a confirmed bookmark and the remaining steps. This **working memory** lives in the Go process. The model cannot reach into these fields.

Run this conversation from course/ai-engineer. First write down two predictions. Which game will the first open 1 show? Which game will the last one show?

```sh
go run . -lang en agent <<'END'
search nine
open 1
mark
state
search six
state
open 1
END
```

## Trace the missing bookmark

Mark prints pending game-9. This is a proposal. The first state still shows an empty bookmark. Searching for six replaces the hits, clears the open document and cancels the proposal. The next state has an empty pending value. Result 1 now refers to game six: the text reports a win with Black. Compare the two source addresses. A rank is a position in the latest list. A slug is the document’s stable name.

```sh
go run . -lang en agent <<'END'
state
open 1
END
```

The second run begins with zero hits and five steps. Opening hit 1 fails. What would have to change to keep a bookmark after the program exits? You would need persistent storage and a way to associate the record with its reader. For this exercise, two separate runs demonstrate the boundary. Find the line in agentLab that creates a fresh session.

## Trace the session on paper

| After command | First hit | Pending approval |
| --- | --- | --- |
| search nine | game-9 | none |
| open 1 | game-9 | none |
| mark | game-9 | game-9 |
| search six | game-6 | none |

![Which record does “open the first one” refer to now?](/static/course/ai-engineer/memory.webp)

[Assistant code](/course/ai-engineer/source?lang=en&file=agent.go) · [Tests](/course/ai-engineer/source?lang=en&file=agent_test.go) · [Audio (MP3)](/static/course/ai-engineer/29-en.mp3)

Audio transcript — A result number belongs to the latest search. A new search clears the previous selection. A new process starts a separate session. A stable document name distinguishes one source from another.
