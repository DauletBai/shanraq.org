# Why reject a request with the right tool name?

_Lead:_ **Check the field names, type and length before touching the archive.**

## Predict which request will run

An editor wants the ninth game. The first message sends the number 9. The second sends a word and tries to switch languages. The third sends just the word nine. **Argument validation** means checking actual inputs against the rules of an operation. Publishing a schema helps the model compose a call. The handler still has to check the received data.

From course/ai-engineer send the three messages in one session. The state command prints what the session currently remembers.

```sh
go run . -lang en agent <<'END'
call {"name":"archive_search","arguments":{"query":9}}
call {"name":"archive_search","arguments":{"query":"nine","lang":"ru"}}
call {"name":"archive_search","arguments":{"query":"nine"}}
state
END
```

## Read each result

The first STOP explains that query must be a string. The second message has two fields. The reader already selected English with -lang en, so the handler rejects the entire request. The third returns “1 game-9”. Two of five steps remain. In this lab even a rejected attempt consumes a step.

## Count a letter the way the program does

The handler trims surrounding whitespace and counts Unicode code points, the numeric units that encode text. The Kazakh letter ә occupies two bytes in UTF-8 but counts as one code point. Some visible characters contain multiple code points. In TestToolArguments, predict what the 120 and 121 cases will do.

```sh
go test -v -run TestToolArguments .
```

PASS means both expectations held: 120 letters passed, 121 were rejected. Try a query made entirely of spaces. Once trimmed, its length is zero. Explain why changing the JSON string to a JSON number cannot help the editor find the document.

![Why reject a request with the right tool name?](/static/course/ai-engineer/arguments.webp)

[Assistant code](/course/ai-engineer/source?lang=en&file=agent.go) · [Tests](/course/ai-engineer/source?lang=en&file=agent_test.go) · [Audio (MP3)](/static/course/ai-engineer/27-en.mp3)

Audio transcript — The handler checks the tool name, fields and argument types. An empty query is rejected. The limit counts code points. The reader selects the language of the archive.
