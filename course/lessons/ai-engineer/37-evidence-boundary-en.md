# The quotation is exact. Why might the answer still be wrong?

_Lead:_ **Separate evidence that a passage came from a card from evidence that it answers the question.**

An untrusted document is externally supplied text with no authority to direct the application. The archive serializes the question and source passages into separate JSON fields. The server takes the link from the selected card. This preserves provenance, meaning where the quotation came from. JSON structure alone establishes neither truth nor relevance.

## Run the experiment

The fixture puts a note about label colours beside the chess result. The reader asked about game nine. Predict which of three selections verify accepts: the exact result, the exact note, or an invented cancellation.

Working directory — `course/ai-engineer`.

```sh
go test -v -count=1 -run TestReleaseEvidence .
```

## Check the result

The first two pass the substring check. The invented statement fails. Mark each accepted quote as relevant or irrelevant, and locate the assertion that its URL comes from the card. Hand an editor one example that needs a relevance judgement after technical verification.

![The quotation is exact. Why might the answer still be wrong?](/static/course/ai-engineer/release-lab.webp)

[Source](/course/ai-engineer/source?lang=en&file=release_test.go) · [Audio (MP3)](/static/course/ai-engineer/37-en.mp3)

Audio transcript — Separate evidence that a passage came from a card from evidence that it answers the question. An untrusted document is externally supplied text with no authority to direct the application. The archive serializes the question and source passages into separate JSON fields. The server takes the link from the selected card. This preserves provenance, meaning where the quotation came from. JSON structure alone establishes neither truth nor relevance.
