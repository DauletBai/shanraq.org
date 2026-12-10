# Two passages match. How many actually fit?

_Lead:_ **Build a prompt from the retrieved cards and find the exact boundary at which the second source drops out.**

## Leave room for the model
In lesson 20 you found nearest neighbors. Now the retrieved text must fit into a single call to a language model. A **context window** is the capacity of that call, measured in tokens. A token is a piece of text chosen by that model’s tokenizer; a single word may take several tokens. With a 2,048-token window and 128 reserved for generation, the entire input can occupy at most 1,920 tokens. The service’s formatting, your instructions and the question all use part of that allowance. Only the remainder is available to sources.
## Why does the experiment count bytes?
A **byte** measures data size. Go measures a UTF-8 string’s length in bytes. That length is available before sending anything; the exact token count depends on the model. Our client separately limits the combined byte length of the instructions and prompt. This teaching threshold makes selection reproducible offline. In the live request num_ctx and num_predict set the window and output limit in tokens. Lesson 25 reads the reported input count.
## Run without a server
Use Go 1.27.5 from course/ai-engineer. If you are still in lab/catalog, cd ../.. moves up two directories. For a fresh copy see [lesson 16](/read/ai-engineer-16-keys?lang=en). Your copy needs stream.go. The -paragraphs flag splits the bulletin into passages, -lang en selects English records, and budget prints a plan without contacting a model. Both the archive and seminar notices contain noon. Will both fit at 410 bytes?

```sh
go run . -lang en -paragraphs -data lab/bulletin.json budget noon
go run . -lang en -paragraphs -data lab/bulletin.json -input-bytes 410 budget noon
```

With the default 1,024-byte limit you get selected=2/2 and prompt_bytes=418. At 410, one passage fits in 368 bytes. The first passage travels intact; cutting through a quotation would make it hard to verify. Try 418, 417, 368 and 367. Expect two sources, one, one and an error respectively. Explain why “best passage exceeds budget” requires a different response from finding no matching passage.

![Two passages match. How many actually fit?](/static/course/ai-engineer/budget.webp)

[Client source](/course/ai-engineer/source?lang=en&file=stream.go) · [Lab tests](/course/ai-engineer/source?lang=en&file=stream_test.go) · [Audio (MP3)](/static/course/ai-engineer/21-en.mp3)

Audio transcript — Reserve room for the answer before adding sources. You can count bytes in advance. Token counts depend on the model. At the budget boundary check that the quotation stays intact.
