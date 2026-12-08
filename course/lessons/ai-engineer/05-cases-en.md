# Turn a retrieval error into a repeatable experiment

_Lead:_ **Label four queries before you run them. Learn to spot a failure even when search returns a real article.**

In the last lesson the assistant quoted a real match report in response to a weather question. Where did the error enter? Start with retrieval in isolation. If it passes a chess report downstream for a question about humidity, the model already has an opportunity to go wrong.

## Make a prediction on paper

Open `archive.json` in `course/ai-engineer`. Use the English documents so all three language groups can repeat the same experiment. The game-six text names Sindarov; the game-nine text contains the word draw. Neither records humidity. In this small lab we define the intent of `Sindarov` as finding the body that names him. In a real newsroom that short query might need clarification.

Each line of `lab/development.tsv` is one case. On the left is the expected article slug, or a dash if no source answers the query. One tab separates it from the query on the right. A human labels the case after reading the archive. Predict the first result for `humidity during game` before running anything. Underline the one query word shared by both articles.

```sh
go run . -lang en search 'humidity during game'
go run . -lang en eval lab/development.tsv
```

## Read the trace

```text
game nine draw       want=game-9  got=game-9  score=3
Sindarov             want=game-6  got=game-6  score=1
temperature          want=-       got=-       score=0
humidity during game want=-       got=game-6  score=1
```

In the last row both articles are irrelevant: both contain game, neither reports humidity. A tie is broken by slug, putting game-6 first. The score counts distinct matching terms. A score of one is not a probability.

For queries with evidence, the correct article came first twice out of two. For queries without evidence, search correctly returned nothing once out of two. Reporting only “three out of four” hides which behaviour needs attention. This experiment tested what might be passed to a model; it never called one.

## Try it yourself

Copy the file to `lab/mine.tsv`. Add a row labelled game-9 for `32.Qc4` and a row labelled with a dash for `ticket price game nine`. Record the labels from the archive first. Then run `go run . -lang en eval lab/mine.tsv`. Checkpoint: the counts become 3/3 and 1/3. If yours differ, check the language, tab separator and filename.

Hand in your two rows and one sentence explaining a failure. To transfer the exercise to another language, create a separate file for a weather query in a language supported by the archive and select its language flag. A reported 0/0 means you supplied no cases for that group. Next we will test whether a stricter cutoff helps.

![Archive cards being sorted by expected outcome.](/static/course/ai-engineer/cases.webp)

[Audio (MP3)](/static/course/ai-engineer/5-en.mp3) · [Code and query sets](https://github.com/DauletBai/shanraq.org/tree/main/course/ai-engineer)

Audio transcript — Label the expected source before running search. Count correct sources and correct refusals separately. Matching a chess term provides no evidence about the weather.
