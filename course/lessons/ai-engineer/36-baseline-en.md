# How do you catch an archive that fails in just one language?

_Lead:_ **Run the same tasks in three languages and count correct refusals separately from successful retrievals.**

In lesson 35 a change of permissions changed the answer. Now permissions stay fixed while the language varies. A control set contains examples labelled in advance for comparing releases. Each TSV file in lab/release separates the expected result from the query with a tab. The label game-6 identifies a specific card. A dash means the archive lacks evidence.

## Run the experiment

Before running the command, decide what a reader asking about a barometer should receive. The evaluator prints want (expected source), got (retrieved source) and score (matching terms). Work out the fraction of known sources recovered and the fraction of unsupported questions correctly declined.

Working directory — `course/ai-engineer`.

```sh
for lang in ru kz en; do
    go run . -lang "$lang" eval "lab/release/$lang.tsv"
done
```

## Check the result

Expect 2/2 sources and 1/1 refusals in each language. Three examples establish only those cases. Copy the English file and change “nine draw” to “ninth stalemate” while keeping the game-9 label. The reader may mean the same game, but the spelling has changed. Submit three pairs of scores and explain one miss.

![How do you catch an archive that fails in just one language?](/static/course/ai-engineer/release-lab.webp)

[Source](/course/ai-engineer/source?lang=en&file=lab/release/en.tsv) · [Audio (MP3)](/static/course/ai-engineer/36-en.mp3)

Audio transcript — Run the same tasks in three languages and count correct refusals separately from successful retrievals. In lesson 35 a change of permissions changed the answer. Now permissions stay fixed while the language varies. A control set contains examples labelled in advance for comparing releases. Each TSV file in lab/release separates the expected result from the query with a tab. The label game-6 identifies a specific card. A dash means the archive lacks evidence.
