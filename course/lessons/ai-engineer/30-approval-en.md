# Who gets the last word on a bookmark?

_Lead:_ **Give the assistant three steps and confirm exactly the source you opened.**

## Count attempts before running

A **step budget** limits how many actions a session may attempt. Even a free local model can keep proposing a fruitless search. With -steps 3, searching, opening a hit and proposing a bookmark consume the entire allowance. Inspecting state and the reader’s own confirmation remain available.

Run the scenario in course/ai-engineer. First circle the line where the bookmark will actually be saved.

```sh
go run . -lang en -steps 3 agent <<'END'
search nine
open 1
mark
state
search six
confirm game-6
confirm game-9
confirm game-9
state
END
```

## Explain three stops

After mark, pending holds game-9 and bookmark is empty. There are no steps left for search six. Confirming game-6 does not match the pending source and leaves the proposal intact. The first confirm game-9 records the bookmark in session memory and clears pending. Repeating it finds nothing left to confirm. The final state has steps=0, hits=1 and bookmark="game-9". In an interactive run, the reader enters confirm after seeing the source. The script replays that input for the experiment.

## Acceptance exercise

```sh
go test -v -run TestArchiveSession .
```

Reduce the budget to two and repeat. Can confirmation alone create a bookmark? No proposal exists because mark could not run. Compare this failure with lesson 29, where a new search cancelled an existing proposal. Submit two short state outputs and explain why each attempt stopped. An editor should be able to trace the open source, the reader’s confirmation and the spent steps.

![Who gets the last word on a bookmark?](/static/course/ai-engineer/approval.webp)

[Assistant code](/course/ai-engineer/source?lang=en&file=agent.go) · [Tests](/course/ai-engineer/source?lang=en&file=agent_test.go) · [Audio (MP3)](/static/course/ai-engineer/30-en.mp3)

Audio transcript — A step budget limits the assistant’s attempts. Proposing a bookmark and confirming it are separate actions. The confirmed bookmark lasts until the session ends.
