# The connection broke. Resume the draft or start again?

_Lead:_ **Distinguish a reader cancellation, a temporarily busy server and a missing final event. Count the attempts for each.**

## Identify who stopped
**Cancellation** is the caller deciding to stop work. Go carries that decision in a context.Context shared by the wait and HTTP request. Ctrl+C cancels the command-line client’s context. A **retry** is a fresh request. Even for the same question the model can start a different sentence. Appending attempt two to attempt one could attach one attempt’s source number to another attempt’s quotation.
## Predict the outcome before running
HTTP 503 means the service is temporarily unavailable. This lab pauses for 150 milliseconds and tries once more. An unexpected EOF also allows one fresh attempt with an empty buffer. A buffer holds unconfirmed pieces in memory. Cancellation allows no retry. An invalid quotation also stops the client. This policy is for reading an archive; repeating a call to a metered service may incur a charge.

```sh
go test -v -count=1 -run 'TestRestart|TestCancel' .
```

The unfinished test breaks attempt one and completes attempt two. Expect two requests and one published quotation. always_unfinished breaks both: expect two requests, an error and no reader output. In TestCancel the local server sends the first piece before cancellation stops the request. The attempt count stays at one. The -count=1 flag makes Go execute the experiment again instead of returning a cached result.
## Reconstruct the incident
Write three columns: cause, allowed request count and what the reader sees. Add busy, where the first call receives 503. Compare it with the rejected quotation from lesson 22. Neither first attempt supplies an answer, yet the retry decisions differ. If the last event is lost, usage for that attempt is unknown. Recording zero would hide a possible cost. You will need this distinction in the next lesson.

![The connection broke. Resume the draft or start again?](/static/course/ai-engineer/restart.webp)

[Client source](/course/ai-engineer/source?lang=en&file=stream.go) · [Lab tests](/course/ai-engineer/source?lang=en&file=stream_test.go) · [Audio (MP3)](/static/course/ai-engineer/24-en.mp3)

Audio transcript — Stop on cancellation. A temporary failure can allow one fresh attempt. Start with an empty buffer. Keep the unfinished answer out of the reader’s output.
