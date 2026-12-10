# The first piece arrived. Why hold back the quotation?

_Lead:_ **Assemble a sequence of events and identify the first point at which the reader can receive a checked answer.**

## Two layers of JSON
A **stream** delivers pieces while the server is still working. Ollama sends events as NDJSON: each line contains a separate JSON object. An event describes delivery. Inside its response field is a piece of another text, the eventual JSON with source and quote. The surrounding quotes and backslashes encode a string. A network packet can end halfway through a line; the JSON decoder finds object boundaries.

```text
{"response":"{\"source\":1,","done":false}
{"response":"\"quote\":\"The archive closes at six.\"}","done":true,"prompt_eval_count":120,"eval_count":30}
```

Work through the example on paper. The first event gives a number but neither the whole quote nor proof of completion. Join the response values in order, including the value in the last event. This produces the lesson 22 object. done=true marks completion. A reason of length means the output reached its limit; our client rejects that result.
## Break the stream on paper first
Run the local test from the project directory. In missing_final_event the server ends delivery after one line. End of input is called EOF. Even a plausible draft that lacks a final event counts as unfinished. The complete case checks both lines and the quotation.
```sh
go test -v -run TestStreamEvents .
```
## Connect the model
Open the installed Ollama app or run ollama serve in another terminal. The first command downloads the model. The second asks a question about the included English chess archive. This uses the setup from the opening block; PostgreSQL is optional here.

```sh
ollama pull qwen2.5:3b
go run . -lang en stream 'How did game nine end?'
```

Each fragment bytes diagnostic shows a piece arrived. The number of pieces varies. readEvents accumulates them privately. Only after checking completion, shape and evidence does the client write the quote and source URL, or NO_EVIDENCE, to the reader. Redirect standard output to a file by appending > answer.txt: diagnostics remain in the terminal and the file contains the reader’s result. Identify which observation shows progress and which supports publishing the answer. [Ollama response format](https://docs.ollama.com/api/generate)

![The first piece arrived. Why hold back the quotation?](/static/course/ai-engineer/stream.webp)

[Client source](/course/ai-engineer/source?lang=en&file=stream.go) · [Lab tests](/course/ai-engineer/source?lang=en&file=stream_test.go) · [Audio (MP3)](/static/course/ai-engineer/23-en.mp3)

Audio transcript — An arriving fragment shows that delivery is in progress. Keep the pieces in order, wait for the final event and verify the quotation before displaying it.
