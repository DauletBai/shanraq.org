# A ranking always has a winner. Does the archive have an answer?

_Lead:_ **Run an acceptance experiment that counts useful evidence and unsupported questions separately.**

## Freeze the protocol
Work from the project directory with the original lesson 12 vectors. Before running anything, label four questions: records shut → archive; pool → pool; meeting → seminar; ticket price → none. The opening time is recorded; the price is missing. Log the first ID from each method. Give an empty list its own symbol.
```sh
go run ./cmd/retrieval -q 'records shut'
go run ./cmd/retrieval -q pool
go run ./cmd/retrieval -q meeting
go run ./cmd/retrieval -q 'ticket price'
```
## Explain the denominators
On the three answerable questions the fraction with the correct top result (Hit@1) is 1/3 for words, 3/3 for fixture vectors and 3/3 after fusion. On the **one** unsupported question, lexical search returns an empty list while the other two nominate the pool. A system that always answers from its top hit would be at risk on that case. We measured candidate retrieval; no answer generator ran. Write an editorial rule: naming a price requires evidence that states both the amount and what it buys.
## Blind acceptance
The same author designed the vectors and the questions. This is a demonstration set. Ask someone else for six unseen questions: an exact term, a paraphrase and an unsupported question in each of two languages. Seal the labels in a separate file, record model version and k, then use `-model all-minilm` for each question. Reveal labels afterwards. Calculate Hit@1 on answerable questions only. Separately count unsupported questions that still got a candidate. Save the evidence sentence for each success. Deliver a results table, one explained error and a decision about which configuration deserves a larger trial.

![Sealed questions and a tally counter](/static/course/ai-engineer/holdout.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=cmd/retrieval/main.go) · [Audio (MP3)](/static/course/ai-engineer/15-en.mp3)

Audio transcript — A ticket price question might concern the pool, yet the bulletin gives no price. Count those questions separately and keep the actual evidence for each answer.
