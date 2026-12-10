# What did two answers cost, and what is missing from the third?

_Lead:_ **Account for tokens across a set of questions and show which part of the cost you could actually measure.**

## Read the final counters
In Ollama’s final event prompt_eval_count reports processed input tokens; eval_count reports generated output tokens. They measure different work. Lesson 21 counted bytes for an admission check. Lesson 23 counted events to observe delivery. Neither substitutes for the model’s counters. The client prints completed_input and completed_output when both counters are available. For missing data it prints completed_usage=unknown.
## Reproduce the estimate on paper
A **rate** is a price per stated unit. Use invented teaching rates of 2 dollars per million input tokens and 8 per million output tokens. Local Ollama does not bill at these rates. The first request uses 120 input and 30 output tokens; the second uses 80 and 10. Totals are 200 and 40. The estimate is (200 × 2 + 40 × 8) / 1,000,000 = 0.000720 dollars. Which saves more, cutting 20 input tokens or 10 output tokens? At these rates the output reduction saves twice as much.

```sh
go test -v -count=1 -run TestMeter .
go run . -lang en stream 'How did game nine end?'
go run . -lang en stream 'How did game six end?'
```

The first command runs a reproducible example and prints input=200 output=40 example_usd=0.000720. The next two require the running Ollama model from lesson 23. For each question record the model, question, returned source, attempts, input, output and cost at the teaching rates. Add input and output separately and recompute the combined cost. Your model’s counters may differ from the worked example.
## Audit the boundary
Imagine a third request: the first attempt lost its connection and the second completed. The final counters belong only to the completed attempt. Keep a separate row for the lost attempt with usage marked unknown. The sum of known costs is the measured portion; the total for all attempts is still undetermined. Hand in two tables: measured calls and calls with missing counters. Attach one example where saving tokens excluded necessary evidence, and explain which check exposed the loss.

![What did two answers cost, and what is missing from the third?](/static/course/ai-engineer/meter.webp)

[Client source](/course/ai-engineer/source?lang=en&file=stream.go) · [Lab tests](/course/ai-engineer/source?lang=en&file=stream_test.go) · [Audio (MP3)](/static/course/ai-engineer/25-en.mp3)

Audio transcript — Add input and output separately. Apply each rate to its stated unit. A lost final event leaves usage unknown. Label which attempts your total includes.
