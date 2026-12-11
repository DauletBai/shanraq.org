# The release starts but the answers vanish. What should you roll back?

_Lead:_ **Switch between two local releases and prove that retrieval quality recovers.**

A release is a reproducible combination of program, data and settings. Rolling back restores the last verified combination. Both versions in this exercise share a binary and identical copies of the archive. Only min-score changes: v1 requires one matching term and v2 requires three. The active file selects the current version.

## Run the experiment

Predict which metric from lesson 36 will reveal the fault first. The script creates a temporary directory and runs the actual archive program. Candidate v2 starts normally but loses required sources. At the first failed check the script stops testing the candidate, points back to v1 and repeats the checks for every language.

Working directory — `course/ai-engineer`.

```sh
sh lab/release/rehearse.sh
```

## Check the result

Acceptance requires restored=v1 and recovered scores of 2/2 and 1/1 for every language. Submit the language table, trace, both p95 values and external model charge. For your defence, edit a sentence in a copy of archive.json, use list and ask with that copy and a running Ollama, and verify the exact citation. Disconnect the model and record how a connection error differs from an unsupported answer. The rehearsal only changes its temporary directory.

## Commands for the defence

Copy the archive to a temporary file. Edit a sentence in the English game-9 card, retaining game and nine. If needed, select the installed Ollama model with -model. The final command uses a closed local port to reproduce an unavailable model.

```sh
snapshot=$(mktemp)
cp archive.json "$snapshot"
"${EDITOR:-vi}" "$snapshot"
go run . -lang en -data "$snapshot" list
go run . -lang en -data "$snapshot" ask "How did game nine end?"
go run . -lang en -data "$snapshot" -endpoint http://127.0.0.1:1 ask "game nine"
```

![The release starts but the answers vanish. What should you roll back?](/static/course/ai-engineer/release-lab.webp)

[Source](/course/ai-engineer/source?lang=en&file=lab/release/rehearse.sh) · [Audio (MP3)](/static/course/ai-engineer/40-en.mp3)

Audio transcript — Switch between two local releases and prove that retrieval quality recovers. A release is a reproducible combination of program, data and settings. Rolling back restores the last verified combination. Both versions in this exercise share a binary and identical copies of the archive. Only min-score changes: v1 requires one matching term and v2 requires three. The active file selects the current version.
