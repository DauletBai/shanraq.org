# How do you combine two rankings with different scales?

_Lead:_ **Fuse term and vector search, then trace the winning score back to its two contributions.**

## The units problem
One search counts shared words. The other measures cosine similarity. Multiplying lexical scores by one hundred leaves that list unchanged but may change a sum of raw scores. Use positions instead. Reciprocal Rank Fusion adds 1/(k + position) for each appearance. Positions start at one; our lab sets k to 60.
## Calculate before running
For pool, both searches place the pool first. Its score is 1/61 + 1/61 ≈ 0.0328. A candidate absent from one list earns zero there. Run:
```sh
go run ./cmd/retrieval -q pool
go run ./cmd/retrieval -q 'ticket price'
```
The second question has an empty lexical list. Fusion still returns pool first, entirely on the vector ranking. Find `fuse` in the source and explain why this function has no way to know a ticket price.
In fuse, index i starts at zero. Adding one converts the index to a rank:

```go
for _, list := range lists {
    for i, c := range list {
        scores[c.id] += 1 / float64(60+i+1)
    }
}
```

## Force a disagreement
In a copy change only the fixture query vector for pool from (0,1) to (2,0). Now pool ranks first for words and third for direction. Compare its 1/61 + 1/63 with the archive’s single 1/61. Restore the vector. Record the winner and the quotation the reader could inspect. Fusion proposes evidence; the decision to admit an answer comes later. [RRF reference](https://www.elastic.co/docs/reference/elasticsearch/rest-apis/reciprocal-rank-fusion)

![Two lists of archive cards](/static/course/ai-engineer/fusion.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=cmd/retrieval/main.go) · [Audio (MP3)](/static/course/ai-engineer/14-en.mp3)

Audio transcript — One search found an exact word. The other found related passages. Write down each passage’s position in each list. A missing passage earns zero from that list.
