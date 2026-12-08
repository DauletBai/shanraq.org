# What did the model actually receive? Testing the HTTP exchange

_Lead:_ **Capture the request for one question and replay three model replies through a local server. Use the results to distinguish a retrieval failure from a quotation failure.**

## Start with a discrepancy

An editor asks about game nine and sees an accurate quotation. Does that prove that only eligible documents reached the model? A weak candidate might have slipped into the request even if the model ignored it. To find out, examine both directions of the exchange.

You need lesson seven, Go and the `course/ai-engineer` directory. A test double is a small stand-in whose behaviour you control. Go’s `net/http/httptest` starts one on an available local port. The client sends a real HTTP message and the test supplies the reply. This lab runs without an API key, Ollama or a downloaded model.

**Data flow:** question and numbered passages → HTTP server → index and quote → check the chosen passage → return the archive URL.

## Look inside the request

Before opening [contract_test.go](/course/ai-engineer/source?lang=en&file=contract_test.go), predict the call count, source count and number of the first passage for `game nine` at threshold two. Compare your prediction with the decoded contents of the prompt field:

```json
{
  "question": "game nine",
  "sources": [
    {
      "number": 1,
      "text": "Game nine ended in a draw. Instead of 32.e5, the stronger move was 32.Qc4."
    }
  ]
}
```

In the outer JSON, prompt is a string. The test handler first decodes the HTTP body, then decodes that string as a second JSON document. The two decoding steps mirror the wire format. Sources are numbered from one within the filtered list. Here, number one happens to refer to the ninth game.

## Three replies to one question

Suppose the response field contains this selection:

```json
{
  "source": 1,
  "quote": "Game nine ended in a draw."
}
```

The program finds the quote in the chosen passage and takes the URL from the archive. Predict what happens in two more cases. Source 2 with the quote Black points outside the list that was sent. Source 1 with *Game nine ended in a win.* has a valid index but supplies words absent from that passage. Both should produce errors. A deliberate refusal has its own representation: source zero and an empty quote.

```sh
go test -run '^TestModelContract$' -count=1 -v
```

Find the three subtests in the output: `exact_quote`, `excluded_source` and `altered_quote`. Each checks for one model call and inspects the submitted evidence. If the list assertion fails after a change, start with retrieval and the threshold. If the list is correct but the invented quotation passes, inspect verify. The failing assertion helps you locate the faulty stage.

## Extend the experiment

In your copy, add a fourth row to the test table: source 1 with a quote consisting entirely of spaces. Predict whether it should raise an error. Run the same command and explain the result using the `strings.TrimSpace` check in [archive.go](/course/ai-engineer/source?lang=en&file=archive.go). Submit the new row and its subtest output. Finally, could an exact quote still be irrelevant to a question about rain? Give the editor one such question and a genuine but irrelevant quotation.

![Two paper extracts under a magnifier illustrate checking a request against a reply.](/static/course/ai-engineer/contract.webp)

[Audio (MP3)](/static/course/ai-engineer/8-en.mp3)

Audio transcript — A local test server receives a real request and returns a known reply. Check the submitted passages, the source number and the quotation. A passing exchange test leaves the real model’s understanding of the question to a separate evaluation.
