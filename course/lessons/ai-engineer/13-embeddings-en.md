# Who turns a sentence into a vector?

_Lead:_ **Replace the paper arrows with a local encoder and check the shape of the API response.**

## One batch in one space
Last time we assigned the coordinates ourselves. An encoder maps a text into a vector of fixed length. Imagine locating two streets using maps with different origins: having the same number of coordinates does not make the addresses comparable. Send the question and all three passages to the same version of the same model.
## Run the encoder
Install Ollama and open the app or run `ollama serve` in another terminal. The first command downloads the model; the second runs inside the course project against your local server. Predict the top source.
```sh
ollama pull all-minilm
go run ./cmd/retrieval -model all-minilm -q 'when does the archive close?'
```
Inspect `embed` in the lab source. The JSON input list holds the question first, followed by three passages. Expect four arrays in that order. The program checks HTTP status, response count and matching vector lengths before calculating similarity. For a connection error, check the server. For a 404, inspect the model name with `ollama list`. Record a failed call separately from an empty search result.
The /api/embed request has this shape (shortened to two texts):

```json
{
  "model": "all-minilm",
  "input": [
    "when does the archive close?",
    "The archive closes at noon."
  ]
}
```

## Test transfer
Save the model name and ID from `ollama list`, your question and all three ranks. Repeat with the Russian question «когда закрывается архив?» against the same English passages. Record the first candidate and the sentence that would answer the reader. One good match cannot establish multilingual quality. Re-embed both documents and questions when switching encoders. [Ollama API contract](https://docs.ollama.com/api/embed)

![Individual archive slips entering a scanner](/static/course/ai-engineer/embeddings.webp)

[Lab source](/course/ai-engineer/source?lang=en&file=cmd/retrieval/main.go) · [Audio (MP3)](/static/course/ai-engineer/13-en.mp3)

Audio transcript — Send the question and three passages to one model. Check the number of outputs and the length of each vector. When you switch models, embed the entire archive again.
