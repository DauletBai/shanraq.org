"""Install the course or append a verified block to an existing series."""

import argparse

from pathlib import Path

from publish import LESSONS, parse

UNITS = (
    ("01-archive", "import"),
    ("02-retrieval", "rank"),
    ("03-answer", "verify"),
    ("04-evaluation", "archive"),
    ("05-cases", "cases"),
    ("06-threshold", "threshold"),
    ("07-gate", "gate"),
    ("08-contract", "contract"),
    ("09-passages", "passages"),
    ("10-tradeoffs", "tradeoffs"),
    ("11-vocabulary", "vocabulary"),
    ("12-cosine", "cosine"),
    ("13-embeddings", "embeddings"),
    ("14-fusion", "fusion"),
    ("15-holdout", "holdout"),
    ("16-keys", "keys"),
    ("17-ledger", "ledger"),
    ("18-storage", "storage"),
    ("19-revision", "revision"),
    ("20-neighbors", "neighbors"),
    ("21-budget", "budget"),
    ("22-contract-shape", "contract-shape"),
    ("23-stream", "stream"),
    ("24-restart", "restart"),
    ("25-meter", "meter"),
    ("26-toolcard", "toolcard"),
    ("27-arguments", "arguments"),
    ("28-dispatch", "dispatch"),
    ("29-memory", "memory"),
    ("30-approval", "approval"),
    ("31-handshake", "mcp"),
    ("32-resource", "mcp"),
    ("33-search-tool", "mcp"),
    ("34-deadline", "mcp"),
    ("35-reader-rights", "mcp"),
    ("36-baseline", "release-lab"),
    ("37-evidence-boundary", "release-lab"),
    ("38-private-trace", "release-lab"),
    ("39-load-cache", "release-lab"),
    ("40-release-rollback", "release-lab"),
)
SUMMARIES = {
    "ru": "Создайте на Go помощника по архиву. Практикумы по импорту, поиску, проверке цитат и оценке ответов.",
    "kz": "Go тілінде мұрағат көмекшісін құрыңыз. Деректерді импорттау, іздеу, дәйексөзді тексеру және жауапты бағалау тәсілдерін тәжірибеде меңгеріңіз.",
    "en": "Build an archive assistant in Go. Practise importing evidence, ranking sources, checking quotations and evaluating answers.",
}
ASSETS = "/static/course/ai-engineer"


def quote(value):
    return "'" + value.replace("'", "''") + "'"


def prepare(start=0, stop=None):
    units = UNITS[start:stop]
    yield "BEGIN;"
    yield "SELECT pg_advisory_xact_lock(hashtext('shanraq-ai-engineer'));"
    series = "(SELECT id FROM article_series WHERE slug = 'ai-engineer')"
    if start:
        yield f"""
            DO $guard$ BEGIN
                IF (SELECT count(*) FROM article_series_items WHERE series_id = {series}) <> {start}
                THEN RAISE EXCEPTION 'Expected exactly {start} existing lessons'; END IF;
            END $guard$;
        """
        for number, (stem, _) in enumerate(UNITS[:start], 1):
            yield f"""
                DO $guard$ BEGIN
                    IF NOT EXISTS (
                        SELECT 1 FROM article_series_items i
                        JOIN articles a ON a.id = i.article_id
                        WHERE i.series_id = {series} AND i.position = {number * 10}
                        AND a.slug = 'ai-engineer-{stem}' AND a.status = 'published'
                    ) THEN RAISE EXCEPTION 'Previous lesson missing: {stem}'; END IF;
                END $guard$;
            """
    else:
        yield f"""
            INSERT INTO article_series (slug, cover_url, status, code_lang)
            VALUES ('ai-engineer', '{ASSETS}/archive.webp', 'draft', 'go');
        """
    for lang, summary in SUMMARIES.items():
        yield f"""
            INSERT INTO article_series_i18n (series_id, lang, title, summary)
            VALUES ({series}, '{lang}', 'AI Engineer', {quote(summary)})
            ON CONFLICT (series_id, lang) DO UPDATE SET summary = EXCLUDED.summary;
        """
    for number, (stem, image) in enumerate(units, start + 1):
        slug = quote("ai-engineer-" + stem)
        article = f"(SELECT id FROM articles WHERE slug = {slug})"
        yield f"""
            INSERT INTO articles (
                author_id, slug, original_lang, category, subcategory, cover_url, status
            ) VALUES (
                (SELECT id FROM auth_users WHERE email = 'baimurza.daulet@gmail.com'),
                {slug}, 'ru', 'it', 'programming', '{ASSETS}/{image}.webp', 'draft'
            );
            INSERT INTO article_series_items (series_id, article_id, position)
            VALUES ({series}, {article}, {number * 10});
        """
        for lang in SUMMARIES:
            suffix = "" if lang == "ru" else "-" + lang
            path = LESSONS / "ai-engineer" / (stem + suffix + ".md")
            title, summary, body = parse(path)
            yield f"""
                INSERT INTO article_translations (
                    article_id, lang, title, summary, body_md, source, status
                ) VALUES (
                    {article}, '{lang}', {quote(title)}, {quote(summary)},
                    {quote(body)}, 'ai', 'ready'
                );
            """
    slugs = ", ".join(quote("ai-engineer-" + stem) for stem, _ in units)
    yield f"""
        UPDATE articles SET status = 'published', published_at = now()
        WHERE slug IN ({slugs}) AND status = 'draft';
        UPDATE article_series SET status = 'published' WHERE id = {series};
        SET CONSTRAINTS ALL IMMEDIATE;
        DO $check$
        BEGIN
            IF EXISTS (
                SELECT 1 FROM job_queue j
                JOIN article_series_items i ON j.payload->>'article_id' = i.article_id::text
                WHERE i.series_id = {series} AND j.name = 'syndicate_telegram'
            ) THEN
                RAISE EXCEPTION 'Course lesson queued for Telegram';
            END IF;
        END $check$;
        COMMIT;
    """


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group()
    mode.add_argument("--next-block", action="store_true", help="append lessons 5–6")
    mode.add_argument("--after-six", action="store_true", help="append lessons 7–8")
    mode.add_argument("--after-eight", action="store_true", help="append lessons 9–10")
    mode.add_argument("--after-ten", action="store_true", help="append lessons 11–15")
    mode.add_argument("--after-fifteen", action="store_true", help="append lessons 16–20")
    mode.add_argument("--after-twenty", action="store_true", help="append lessons 21–25")
    mode.add_argument("--after-twenty-five", action="store_true", help="append lessons 26–30")
    mode.add_argument("--after-thirty", action="store_true", help="append lessons 31–35")
    mode.add_argument("--after-thirty-five", action="store_true", help="append lessons 36–40")
    args = parser.parse_args()
    if args.after_thirty_five:
        statements = prepare(35, 40)
    elif args.after_thirty:
        statements = prepare(30, 35)
    elif args.after_twenty_five:
        statements = prepare(25, 30)
    elif args.after_twenty:
        statements = prepare(20, 25)
    elif args.after_fifteen:
        statements = prepare(15, 20)
    elif args.after_ten:
        statements = prepare(10, 15)
    elif args.after_eight:
        statements = prepare(8, 10)
    elif args.after_six:
        statements = prepare(6, 8)
    elif args.next_block:
        statements = prepare(4, 6)
    else:
        statements = prepare()
    print("\n".join(statements))
