# Putting the threshold to work: which documents reach the model?

_Lead:_ **Apply the decision from lesson six to the running assistant. Check which passages enter the request and when the model call can be skipped entirely.**

## Predict the output first

In lesson six you selected a minimum score using labelled examples. Now you are responsible for the running assistant. The archive contains two English articles, titled *Game six* and *Game nine*. An editor asks for `game nine`. Which article survives a threshold of two? What happens at three?

Work in `course/ai-engineer` with Go and the included archive. Everyone uses the English sample in this experiment so the scores are reproducible across lesson languages. Run these commands one at a time:

```sh
go run . -lang en search 'game nine'
go run . -lang en -min-score 2 search 'game nine'
go run . -lang en -min-score 3 search 'game nine'
```

The first prints two rows: `2 game-9` and `1 game-6`. The second keeps the first row. The third exits with empty output. Repeating game inside one document earns just one point because the search counts distinct matching terms. A score of two tells you how many terms matched.

**Request path:** question → retrieval scores → threshold → empty list: abstain; remaining hits: send up to three passages.

## Read the boundary like an editor

Open [archive.go](/course/ai-engineer/source?lang=en&file=archive.go). Search has already sorted the hits by descending score. Once a hit falls below the minimum, every subsequent hit does too.

```go
func qualifying(hits []Hit, minimum int) []Hit {
    for i, hit := range hits {
        if hit.Score < minimum {
            return hits[:i]
        }
    }
    return hits
}
```

The slice `hits[:i]` contains everything before position i. At i = 0 it is empty. On paper, change “less than” to “less than or equal to” and predict the result at a threshold of two. The document exactly at the boundary would disappear. That is a case worth keeping when you refactor.

## Count the calls

```sh
go run . -lang en -min-score 2 ask 'Black'
go test -run '^TestBelowThresholdSkipsModel$' -v
```

Black occurs in the sixth-game article and earns one point. The ask command prints `NO_EVIDENCE`. The test places a local HTTP server behind the retrieval step and marks any request as a failure. A passing test establishes two things: the answer is empty and the model received zero calls. The serve command uses the same ask function. The default threshold is one, preserving the behaviour of the earlier labs.

## Try two new queries

For `game six` and `rain game nine`, record the expected source, observed score and decision at a threshold of two. Check each prediction with search. Why does the second query pass when the article says nothing about rain? Tell a colleague what the filter guarantees and what must still be checked when answering.

![A brass gauge and archive cards illustrate an evidence threshold.](/static/course/ai-engineer/gate.webp)

[Audio (MP3)](/static/course/ai-engineer/7-en.mp3)

Audio transcript — Search ranks articles by distinct matching terms. A threshold of two keeps an article with two matches. An empty list gives an immediate refusal without a model call. Passing the threshold does not establish that the article answers the question.
