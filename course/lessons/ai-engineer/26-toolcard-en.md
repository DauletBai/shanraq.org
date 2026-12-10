# Who actually searches when the model asks for a source?

_Lead:_ **Describe one tool, then follow its name through the Go program to an archive record.**

## From an answer to a request

In lesson 22 you checked the shape of an answer. Imagine the model has not yet seen the report about game nine. How can it ask your application for evidence? A **tool** is an operation the application makes available to a model. A **tool call** is a message naming that operation and supplying its arguments, the inputs it needs. Something still has to execute that message.

Use the Go version in the project’s go.mod. Open a terminal in course/ai-engineer. Both experiments below work offline without a model. Print the description a model would receive.

```sh
go run . agent-schema
```

## Read the contract

The name is archive_search. The parameters describe its inputs. The required list names query, a string of search terms. The reader chooses the archive language at startup. A **corpus** is the collection being searched. By default archive.json contains six records, two games in three languages.

```sh
go run . -lang en agent <<'END'
call {"name":"archive_search","arguments":{"query":"nine"}}
END
```

The shell sends the lines up to END to the assistant. The output “1 game-9” means the first hit has the stable name game-9. The English record contains nine. In the find method locate the point where a message becomes work: search receives documents, a language and the query. Replace nine with lactose. How can you distinguish a working search that found nothing from a broken call? An empty result prints NO_EVIDENCE. A rejected call prints STOP and its reason.

![Who actually searches when the model asks for a source?](/static/course/ai-engineer/toolcard.webp)

[Assistant code](/course/ai-engineer/source?lang=en&file=agent.go) · [Tests](/course/ai-engineer/source?lang=en&file=agent_test.go) · [Audio (MP3)](/static/course/ai-engineer/26-en.mp3)

Audio transcript — A tool describes an available operation. The model may request a search. The application checks that request and searches the chosen archive. A result number points to a document.
