# Where did the answer disappear, and can you tell without logging the question?

_Lead:_ **Reconstruct one request from two events while keeping the reader’s text out of the log.**

A trace is an ordered record of stages in one operation. Each request here gets a temporary number valid only within this run. The stage field names a step and count records how many cards remain. Rank counts search hits. Accept retains hits meeting the two-word threshold.

## Run the experiment

Compare game nine with barometer. Predict which trace reaches zero first. Inspect stageEvent: it accepts a number, a stage name and a count. None of these diagnostic steps needs the reader’s IP, question text or document body.

Working directory — `course/ai-engineer`.

```sh
go test -v -count=1 -run TestReleaseTrace .
```

## Check the result

The first trace reads 2 → 1 and the second 0 → 0. The latter had no candidates to filter. In a copy of the experiment raise the threshold to three to obtain 2 → 0. Explain why this empty answer needs a different repair. The assertion deliberately flags the changed outcome.

![Where did the answer disappear, and can you tell without logging the question?](/static/course/ai-engineer/release-lab.webp)

[Source](/course/ai-engineer/source?lang=en&file=release_test.go) · [Audio (MP3)](/static/course/ai-engineer/38-en.mp3)

Audio transcript — Reconstruct one request from two events while keeping the reader’s text out of the log. A trace is an ordered record of stages in one operation. Each request here gets a temporary number valid only within this run. The stage field names a step and count records how many cards remain. Rank counts search hits. Accept retains hits meeting the two-word threshold.
