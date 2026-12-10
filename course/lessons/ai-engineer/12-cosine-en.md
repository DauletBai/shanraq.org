# What does the angle between a question and a card measure?

_Lead:_ **Predict the ranking on paper before handing the calculation to the Go cosine function.**

## Make a paper model
A vector is an ordered list of numbers. Assign (3,0) to the archive, (0,2) to the pool and (1,1) to the seminar. Give records shut the vector (2,0). We chose these coordinates for the exercise. A learned encoder produces its coordinates from a network; individual axes rarely have convenient names.
## Work one example
The dot product of the question and seminar is 2×1 + 0×1 = 2. Their lengths are 2 and √2. Divide the dot product by the product of lengths to get 0.7071. The archive gets 6/(2×3) = 1, the pool gets zero. Write down the order and check the vector line.
```sh
go run ./cmd/retrieval -q 'records shut'
go run ./cmd/retrieval -q meeting
```
The fixture gives meeting the direction (1,1). The seminar now comes first. The remaining cards tie, so the program sorts them by ID.
In cosine, one pass accumulates the numerator and the two squared lengths:

```go
for i := range a {
    dot += a[i] * b[i]
    aa += a[i] * a[i]
    bb += b[i] * b[i]
}
```

## Break the calculation
In a copy change the archive to (30,0). Its cosine with the first query stays one. Try (0,0): the function returns an error because the denominator is zero. Restore the original. Explain why a value of one describes equal directions yet tells you nothing about closing time until you read the actual passage.

![Arrows of different lengths on a plane](/static/course/ai-engineer/cosine.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=cmd/retrieval/main.go) · [Audio (MP3)](/static/course/ai-engineer/12-en.mp3)

Audio transcript — Imagine two arrows. Double the length of one while keeping its direction. The cosine stays the same. Now turn it through a right angle and calculate the similarity again.
