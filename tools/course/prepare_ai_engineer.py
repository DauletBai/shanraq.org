"""Print the atomic first-block release to stdout for psql with ON_ERROR_STOP."""

from pathlib import Path

from publish import LESSONS, parse

UNITS = (
    ("01-archive", "import"),
    ("02-retrieval", "rank"),
    ("03-answer", "verify"),
    ("04-evaluation", "archive"),
)
SUMMARIES = {
    "ru": "Создайте на Go помощника по архиву. Четыре практикума об импорте, поиске, цитировании и оценке ответов.",
    "kz": "Go тілінде мұрағат көмекшісін құрыңыз. Төрт тәжірибелік сабақта дерек импорттап, іздеу, дәйексөз таңдау және жауапты бағалау тәсілдерін меңгересіз.",
    "en": "Build an archive assistant in Go. Four labs cover importing evidence, ranking sources, quoting a passage and evaluating answers.",
}
ASSETS = "/static/course/ai-engineer"


def quote(value):
    return "'" + value.replace("'", "''") + "'"


def prepare():
    yield "BEGIN;"
    yield "SELECT pg_advisory_xact_lock(hashtext('shanraq-ai-engineer'));"
    # A collision aborts the transaction, including any partially inserted pages.
    yield f"""
        INSERT INTO article_series (slug, cover_url, status, code_lang)
        VALUES ('ai-engineer', '{ASSETS}/archive.webp', 'draft', 'go');
    """
    series = "(SELECT id FROM article_series WHERE slug = 'ai-engineer')"
    for lang, summary in SUMMARIES.items():
        yield f"""
            INSERT INTO article_series_i18n (series_id, lang, title, summary)
            VALUES ({series}, '{lang}', 'AI Engineer', {quote(summary)});
        """
    for number, (stem, image) in enumerate(UNITS, 1):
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
    yield f"""
        UPDATE articles SET status = 'published', published_at = now()
        WHERE id IN (
            SELECT article_id FROM article_series_items WHERE series_id = {series}
        );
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
    print("\n".join(prepare()))
