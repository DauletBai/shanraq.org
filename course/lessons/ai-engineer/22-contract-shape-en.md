# The model returned valid JSON. Can you trust the quotation?

_Lead:_ **Test the response shape, the card number and the exact words as three separate claims.**

## Agree on the fields
An **instruction** describes the task in words: select a passage answering the question and return an exact quote. A **schema** describes the permitted shape: the JSON object needs an integer source and a string quote. Numbering starts at one and applies only within the source list sent in this request. Zero plus an empty string means “no evidence”. Find choiceSchema in the source: required lists mandatory fields and maximum limits the source number to the number of passages sent.
## Find the error as an editor
In this small example the only card says the archive closes at six. A possible reply:

```json
{
  "source": 1,
  "quote": "The archive closes at six."
}
```

Change six to ten. The JSON still parses, the field types fit and the card exists. Yet the reply now attributes a different time to that card. decodeChoice reads the fields. verify selects the specified card and looks for a literal quotation in its body. Omitting source is also an error: the explicit value zero carries the deliberate refusal.
## Run three different checks
Run these commands in course/ai-engineer. The tests use known local data and work without Ollama.

```sh
go test -v -run TestModelContract .
go test -v -run TestStreamEvents .
```

Find exact_quote, excluded_source and altered_quote in the output. The first accepts a genuine quotation. The second supplies a number outside the offered list. The third changes the result of a chess game inside a correctly shaped string. All three tests should pass: passing a negative case means the client caught the error. Now devise an exact quotation unrelated to the question. Which check would let it through? Literal matching. What is still needed? The relevance check from lesson 15.

![The model returned valid JSON. Can you trust the quotation?](/static/course/ai-engineer/contract-shape.webp)

[Client source](/course/ai-engineer/source?lang=en&file=main.go) · [Lab tests](/course/ai-engineer/source?lang=en&file=contract_test.go) · [Audio (MP3)](/static/course/ai-engineer/22-en.mp3)

Audio transcript — A schema checks shape. A number ties the reply to a card. Literal matching detects an altered quote. Then check whether the quotation answers the question.
