# When should search return nothing? Choose a cutoff by the cost of an error

_Lead:_ **Compare three cutoffs on familiar queries. Test your chosen rule once on held-out queries and explain where it fails.**

You are reviewing the archive before release. An editor can look up a missed article by hand, but is particularly concerned about a link that creates the appearance of evidence. Give one penalty point for missing an available source and two for returning an article when the archive cannot answer. The editor supplied these costs for this exercise. Another team might price the same errors differently.

## One control, two kinds of error

Work in `course/ai-engineer` with the set from lesson five. In eval, `-min-score` is the minimum number of distinct matching terms required to return the first article. Imagine setting it to two. Both `Sindarov` and `humidity during game` scored one. Which useful result would you lose in exchange for removing the false hit?

```sh
go run . -lang en -min-score 1 eval lab/development.tsv
go run . -lang en -min-score 2 eval lab/development.tsv
go run . -lang en -min-score 3 eval lab/development.tsv
```

At cutoff one you get 2/2 correct sources and 1/2 correct refusals: two penalty points. At cutoff two you get 1/2 and 2/2: one penalty point. Cutoff three gives the same counts on these four rows. This set cannot distinguish the last two rules. Choose the less restrictive cutoff of two and write it down **before** testing other queries. Here no answerable query returned the wrong article. If your own dataset includes that error, agree on its cost separately.

## Open the holdout

A holdout contains queries you did not use to choose the rule. This lab supplies one in `lab/holdout.tsv`. Checking its results after every edit gradually turns it into another development set.

```sh
go run . -lang en -min-score 2 eval lab/holdout.tsv
```

Explain the rows yourself first. Then check: `Black` points to game six, but one matching term no longer suffices. Conversely, `rain game nine` clears the cutoff on two chess terms even though the archive records no rainfall. The four new queries yield 1/2 correct sources and 1/2 correct refusals, costing three points. More shared words cannot put a weather report into the archive. The cutoff measures overlap. The ask and serve commands still use the first block’s original rules.

## Take the editor’s and engineer’s roles

Have a partner prepare four queries in one supported language, labelling two with sources and two without. Choose your cutoff on the original development set and send the number before seeing the new file. Working alone, commit your choice to your journal before opening the file. Run eval with its language and filename, and save both fractions and a specific failed query.

Submit a short decision note: the cutoff, the cost of each error, results on both sets and one counterexample. What happens on the original four rows if a miss now costs three points and a false hit costs one? Check: cutoffs one and two now cost one and three respectively. Changing the service requirement changes the decision on exactly the same archive.

![A balance scale and sealed envelope illustrate error costs and held-out evaluation.](/static/course/ai-engineer/threshold.webp)

[Audio (MP3)](/static/course/ai-engineer/6-en.mp3) · [Code and query sets](https://github.com/DauletBai/shanraq.org/tree/main/course/ai-engineer)

Audio transcript — Choose a cutoff on familiar questions. Write it down before testing. With fresh questions, count missed sources and false hits separately.
