# From a Go blog to an evidence archive

_Summary:_ **Start without installing a model. Use a chess report to discover what a token is, what the model sees and how to check an answer. Then open the Go archive.**

## Why learn AI engineering as a developer?

Imagine an interview question: “We have thousands of documents. How would you build a service that finds an answer for a colleague and shows where it came from?” You will solve a small version of that problem with the Shanraq archive. You can show a prospective employer a working service and explain which questions it can answer reliably.

**Kazakhstan.** On 26 November 2026, KAI Academy found **23 vacancies** on hh.kz in a countrywide search for “AI engineer” in job titles. Tasks in the listings included searching company documents and evaluating answer quality. The figure is a snapshot of one title search on one date. [KAI Academy’s vacancy review and search method](https://kai.kz/blogs/kto-takoy-ai-engineer/)

**United States.** LinkedIn’s September 2025 report found that AI engineering accounted for **nearly 7% of all technical postings** on its US platform. That share had risen **63% year over year**. The first figure gives the size of the segment, and the second measures how quickly its share changed. [LinkedIn Economic Graph, AI Labor Market Update, exhibit 5](https://economicgraph.linkedin.com/content/dam/me/economicgraph/en-us/PDF/ai-labor-market-update-header-sept-2025.pdf)

**Looking ahead.** In December 2026 the World Economic Forum published an outlook based on responses from more than 1,500 employers across 55 economies. Respondents expected AI and machine learning specialists to be among the fastest-growing roles over 2027–2032. One skill behind that outlook is already yours to test: can you trace a program’s answer back to a specific sentence in the source document? [World Economic Forum, The Future of Jobs Report 2027](https://www.weforum.org/publications/the-future-of-jobs-report-2027)

## Start with one reader

“How did game nine end?” Imagine this question arriving at Shanraq. By the end of the first block you will have a page that answers with a short quotation and lets the reader open the article. Two reports feature the same players. Which passage should your program send to the model? That decision is part of an AI engineer’s job.

You can do the first exercise on this page. For the programming part, you should be able to use a terminal, use Git, run a Go program, read a struct and check an error. If you are starting out, take our [Go course from first steps to a working blog](/course/go?lang=en). If you already use Go, try this readiness check: can you trace a browser request through a handler to a field in a JSON response? Review [HTTP requests and responses](/read/go-http-shyndyghynda?lang=en) or [JSON and your own API](/read/go-json-pen-oz-api?lang=en) if a step is unfamiliar. The first exercise requires no AI account, Docker installation or database.

## How a model builds an answer

A **large language model (LLM)** takes a sequence and predicts the next **token**, one step at a time. A token is a unit to which the model’s tokenizer assigns a numeric ID. It might represent a word, part of one, a space with some letters, or punctuation. Take the chess move `32.Qc4`. A player sees one move. A model may receive several tokens. The exact split depends on the tokenizer, so counting words alone will not tell you the token count.

A **prompt** is the input we prepare for the task. Ours includes an instruction to select an exact quote, a question and a retrieved passage. These form part of the model’s **context**. Think of an editor’s desk: there may be a thousand articles in the cabinet, but only one lies open for inspection. Our program chooses which archive passages the model can see. Its **context window** limits how many tokens fit in one interaction, including space for the reply. That is why we will build a search step.

## Your first experiment needs no code

Here is the only passage on the desk: “Game nine ended in a draw. Instead of 32.e5, the stronger move was 32.Qc4.” Answer two questions using that passage. How did the game end? How many minutes did White have left?

Check your answers. The first sentence settles the first question. For the second, the passage gives no clock reading. If a model supplied a plausible number of minutes, that invented detail would be a **hallucination**. Keeping a link and checking the quote give the reader a way to challenge the answer.

You’ve just performed the whole task by hand: question → source selection → quotation → verification. In lesson one you will preserve the text and address. In lesson two you will automate selection, in lesson three you will connect a model, and in lesson four you will test both kinds of question. The words counted by the simple search in lesson two can differ from the tokens used by a language model.

## Open the archive

Each record keeps a title, text and source address. The title helps you find the game, the text supplies the quotation, and the address lets the reader check it.

Install Git and Go 1.27.4 or later. If you already have the repository, open its `course/ai-engineer` directory. The program includes two teaching summaries in three languages. It checks quotations against these snapshots. The links lead to the full articles.

```sh
git clone --depth 1 https://github.com/DauletBai/shanraq.org.git
cd shanraq.org/course/ai-engineer
go version
go run . -lang en list
```

Expect two identifiers, `game-6` and `game-9`. Open `archive.json` and underline the English words that establish the result of game nine. Switch the language to `kz`. Notice which identifier stays the same and which fields change.

## Optional lab for readers with a Go blog

Once you can find both records and explain why the clock question has no answer, continue to [the search lesson](/read/ai-engineer-02-retrieval?lang=en). Return to this lab when you want to replace the sample with your own blog.

Read `api.go` in step 34 of the Go course. The list includes a title, language and metadata. Inspect the individual article handler in `main.go` too. Even that response omits `body`. Apply the small extension to the detail response in your own checkout. From the repository root, run the following commands. The blog requires the Go version in its own `go.mod`.

```sh
git apply --check course/ai-engineer/step34-body.patch
git apply course/ai-engineer/step34-body.patch
cd course/go-blog/step-34
go run .
```

In another terminal open `course/ai-engineer`. Run the second command only after a successful import. If the list is empty, check whether the blog contains a post in the selected language.

```sh
go run . -blog http://127.0.0.1:8080 import > imported.json
go run . -data imported.json -lang en list
```

**Your turn.** Pick one record, follow its URL and match a sentence in `body` to the article. Submit the identifier, language, address and verified sentence. If the importer reports missing evidence, check which instance of the blog is listening on port 8080.

![An index card points to a shelf holding the full document.](/static/course/ai-engineer/import.webp)

[Audio (MP3)](/static/course/ai-engineer/1-en.mp3) · [Project code](https://github.com/DauletBai/shanraq.org/tree/main/course/ai-engineer)

Transcript — A title helps you find an article. Its text provides evidence for an answer. Keep the source address with the passage.

Optional video in Russian — [Daniil Belman on tokens and context, starting at 13:07](https://www.youtube.com/watch?v=qxjRBj0MZaQ&t=787s).
