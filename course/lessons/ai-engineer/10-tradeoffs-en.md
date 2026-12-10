# One refusal saved the editor. The next one hid the answer

_Lead:_ **Compare two retrieval policies on the same questions and explain how two identical totals of two out of three hide different failures.**

## Agree on what counts as evidence

In lesson nine, paragraphs prevented a false link between the archive and Sunday. An editor wants paragraph retrieval for every reader. Before agreeing, open the [three labelled cases](/course/ai-engineer/source?lang=en&file=lab/bulletin.tsv). The first column gives the expected source. A dash means there is insufficient evidence. Read the entire bulletin and predict each result.

The query `seminar room` does have an answer: the seminar takes place in Room B. But the seminar is mentioned in paragraph three and the room in paragraph four. A reader understands what the word “It” refers to. Our search counts word matches and cannot resolve that pronoun.

## Change one variable

Run the following commands in the project directory. Keep the corpus, language, questions and threshold fixed. Only the unit of text changes.

```sh
go run . -lang en -min-score 2 -data lab/bulletin.json eval lab/bulletin.tsv
go run . -lang en -min-score 2 -paragraphs -data lab/bulletin.json eval lab/bulletin.tsv
```

**Whole article:** correct sources 2/2, correct refusals 0/1. **Paragraphs:** correct sources 1/2, correct refusals 1/1. A refusal line can still show `score=1`: that is the best candidate’s score before the threshold is applied. This command measures retrieval. It does not call a model or establish that a model gave a false answer.

## Price the decision

Suppose an editor spends ten minutes checking every returned source for an unanswerable question. Each missed answer costs two minutes of manual search. Across these three queries, whole-article retrieval costs ten minutes and paragraphs cost two. Now price an unsupported candidate at one minute and a missed answer at five. The preference reverses. These are assumed costs; measure your own before applying the conclusion.

## Recover the lost answer

Copy `lab/bulletin.json` to a new file and merge only the last two notices into one paragraph by replacing their separator with a space. Predict both fractions, then repeat the second run with the new file. Expect 2/2 and 1/1. Explain why merging the first two notices would spoil the refusal again. You chose this boundary using known examples. To test transfer, write a different bulletin and three new questions before running search. Submit one benefit and one cost of splitting, with the denominators.

![A narrow slip of paper and a whole document on opposite pans of a balance.](/static/course/ai-engineer/tradeoffs.webp)

[Audio (MP3)](/static/course/ai-engineer/10-en.mp3)

Audio transcript — A paragraph separated Sunday from the archive but broke the link between the seminar and its room. Count the two errors separately. Before changing retrieval settings, find out which mistake costs the reader more.
