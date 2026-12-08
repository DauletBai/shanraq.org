"""Generate a fresh course install, or append lessons 5–6 with --next-block."""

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
)
SUMMARIES = {
    "ru": "Создайте на Go помощника по архиву. Шесть практикумов об импорте, поиске, цитировании, оценке ответов и выборе порога выдачи.",
    "kz": "Go тілінде мұрағат көмекшісін құрыңыз. Алты тәжірибелік сабақта дерек импорттап, іздеу, дәйексөз таңдау және жауапты бағалау және іздеу шегін таңдау тәсілдерін меңгересіз.",
    "en": "Build an archive assistant in Go. Six labs cover importing evidence, ranking sources, checking quotes, evaluating answers and choosing a retrieval threshold.",
}
ASSETS = "/static/course/ai-engineer"


def quote(value):
    return "'" + value.replace("'", "''") + "'"


def prepare(next_block=False):
    yield "BEGIN;"
    yield "SELECT pg_advisory_xact_lock(hashtext('shanraq-ai-engineer'));"
    series = "(SELECT id FROM article_series WHERE slug = 'ai-engineer')"
    if next_block:
        yield f"""
            DO $guard$ BEGIN
                IF (SELECT count(*) FROM article_series_items WHERE series_id = {series}) <> 4
                THEN RAISE EXCEPTION 'Expected exactly four existing lessons'; END IF;
            END $guard$;
        """
        for number, (stem, _) in enumerate(UNITS[:4], 1):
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
    start = 4 if next_block else 0
    for number, (stem, image) in enumerate(UNITS[start:], start + 1):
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
    slugs = ", ".join(quote("ai-engineer-" + stem) for stem, _ in UNITS[start:])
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
    parser.add_argument("--next-block", action="store_true")
    print("\n".join(prepare(parser.parse_args().next_block)))
