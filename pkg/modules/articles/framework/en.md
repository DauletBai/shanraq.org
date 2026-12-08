What happens between following a link and reading an article? In Shanraq you can trace the path from route registration to the HTML in your browser. Three examples from the running site show how modules form an application, how a reader gets a page in their language, and how workers share a queue.

## How a module joins the application

A module supplies a name. A module that serves HTTP also implements `Routes`. In Go a type satisfies an interface by declaring methods with the required signatures. At startup the core checks which capabilities each registered module provides.

```go
type Module interface {
    Name() string
}

type RouterModule interface {
    Module
    Routes(r chi.Router)
}
```

Assembly starts in `cmd/app/main.go`. These three registrations sit next to each other:

```go
app.Register(migrations.New())
app.Register(telemetry.New())
app.Register(health.New())
```

`Register` appends a module to a list. Later, `Run` creates a PostgreSQL pool and a chi router, passes shared dependencies through `Runtime`, calls module initializers and registers their routes. Once all templates have been registered, it parses them before starting the HTTP server. A template syntax error can therefore stop a faulty build at startup.

## Two questions about one process

The health module is a small place to start reading. It registers two routes:

```go
func (m *Module) Routes(r chi.Router) {
    if m.rt == nil {
        return
    }

    r.Get("/healthz", m.handleLiveness)
    r.Get("/readyz", m.handleReadiness)
}
```

`/healthz` tells you that the process can answer. `/readyz` also checks the database connection. During a PostgreSQL restart the first check may pass while the second returns HTTP 503. This excerpt shows how long the handler waits:

```go
ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
defer cancel()
if err := m.rt.DB.Ping(ctx); err != nil {
    m.rt.Logger.Warn("readiness check failed", zap.Error(err))
    writeJSON(w, http.StatusServiceUnavailable, map[string]string{
        "status": "degraded",
        "error":  "database unavailable",
    })
    return
}
```

The context limits the check to one second. The server logs the detailed error and sends a short response that monitoring software can act on.

## From Markdown to a page in three languages

For this page the handler resolves the language, loads its title and Markdown, renders the text and passes it to a shared template. The links with `?lang=kz`, `?lang=ru` and `?lang=en` open the corresponding language directly. Rendering on the server puts the text and links in the first HTML response.

```go-html-template
<div class="page">
  <h1 class="page__title">{{ .Title }}</h1>
  <div class="prose">{{ .Body }}</div>
</div>
```

Notice the two different inputs. Go's `html/template` escapes the title. The body comes from the goldmark Markdown renderer with raw HTML disabled. Chroma breaks language-labelled code blocks into tokens, and CSS selects the colours for the current theme. The examples on this page use that same pipeline.

## Which worker gets the next job?

Suppose two workers ask for work at the same instant. Each runs this query inside a transaction:

```sql
SELECT id, user_id, name, payload, run_at, attempts,
       max_attempts, status, last_error, created_at, updated_at
FROM job_queue
WHERE status IN ('pending', 'retry')
  AND run_at <= NOW()
ORDER BY run_at
FOR UPDATE SKIP LOCKED
LIMIT 1
```

The `run_at` condition excludes jobs scheduled for later. The first worker locks the selected row. The second skips it thanks to `SKIP LOCKED`. The first then sets the state to `running`, increments the attempt count and commits. That prevents simultaneous claims on a row. A retried job still needs to account for external actions that may already have succeeded.

## Which parts come from libraries?

The chi router maps an HTTP request to a handler. The pgx driver executes SQL against PostgreSQL, and goose applies schema migrations. The application uses zap for structured logs and Prometheus and OpenTelemetry for metrics and tracing. Shanraq’s core wires these components together and determines their startup order.

## Follow the implementation

Read the [application core](https://github.com/DauletBai/shanraq.org/blob/main/pkg/shanraq/app.go), the [health module](https://github.com/DauletBai/shanraq.org/blob/main/pkg/modules/health/health.go) and the [queue store](https://github.com/DauletBai/shanraq.org/blob/main/pkg/modules/jobs/store.go). Build a blog in the [Go course](/course/go?lang=en), then explore how a small Go service retrieves evidence and returns a source link in the [AI Engineer project](/course/ai-engineer/source?lang=en).
