# Why did the wrong game rank first?

_Summary:_ **Predict the ranking and reproduce a retrieval score by hand.**

## One query, two games
Every language group uses the same English example. Which record comes first for `game`? Write a prediction, then run these commands in the project directory.

```sh
go run . -lang en search 'game'
go run . -lang en search 'game nine draw'
```

Both records score one. A tie is resolved by sorting identifiers, so game six comes first. For the second query, game nine matches `game`, `nine` and `draw`. Game six matches only `game`.

```text
3 game-9
1 game-6
```

## Reproduce the score
The `terms` function lowercases input and keeps each distinct term once. The `search` function filters by language and counts query terms present in either title or body. Try `game game game`. Why is the score still one?

**On your own.** Compare searches for `32.Qc4` and `25...Qxc4`. Predict what changes in the tokens and the results. Write a paraphrase that a human understands but the ranker misses. Keep the question, expected source and actual result for the final lesson.

![Three steps represent increasing numbers of matching terms.](/static/course/ai-engineer/scores.webp)

For the game-nine record, the queries on the cards score one, two and three respectively. Count the red counters to check each score.

[Audio (MP3)](/static/course/ai-engineer/2-en.mp3) · [Project code](https://github.com/DauletBai/shanraq.org/tree/main/course/ai-engineer)

Transcript — Before running search, write down which article should come first. Then compare your prediction with the top result.
