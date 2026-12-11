# The average search is fast. How long do the slower readers wait?

_Lead:_ **Compare lookup latency on the same requests with and without a populated cache.**

The load is four concurrent workers making fifty requests each. Latency is elapsed time for one lookup. For p95 sort the two hundred measurements and take the 190th from the fastest: at least 95 percent finish within that value. An average answers a different question.

## Run the experiment

A cache stores results for reuse. Here three answers are precomputed for one public snapshot, one language and one threshold. The measurement excludes the cost of warming the cache. Predict which mode will be more sensitive to longer cards.

Working directory — `course/ai-engineer`.

```sh
go test -v -count=3 -run TestReleaseLoad .
```

## Check the result

Record both p95_ns values in nanoseconds and repeat three times. There are zero external model calls, so the model charge per request is zero. CPU and memory still have a cost. Design a cache key for the two readers in lesson 35 that includes archive revision, permissions, language, query and threshold. Explain when it must change.

![The average search is fast. How long do the slower readers wait?](/static/course/ai-engineer/release-lab.webp)

[Source](/course/ai-engineer/source?lang=en&file=release_test.go) · [Audio (MP3)](/static/course/ai-engineer/39-en.mp3)

Audio transcript — Compare lookup latency on the same requests with and without a populated cache. The load is four concurrent workers making fifty requests each. Latency is elapsed time for one lookup. For p95 sort the two hundred measurements and take the 190th from the fastest: at least 95 percent finish within that value. An average answers a different question.
