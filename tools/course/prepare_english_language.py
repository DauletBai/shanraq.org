"""Print one atomic first publication of the English speaking course."""
from pathlib import Path

from publish import parse

ROOT = Path(__file__).resolve().parents[2]
LESSONS = ROOT / "course/lessons/english-language"
COVER = "/static/covers/school/english-language/speaking.webp"
SCENES = ("01-hello", "02-again", "03-cafe", "04-route", "05-meeting")
META = {
    "ru": ("Английский язык: говорим с первого урока", "Пять разговорных ситуаций для начинающих. Слушайте британскую речь, повторяйте по подсветке и отвечайте за собеседника."),
    "kz": ("Ағылшын тілі: алғашқы сабақтан бастап сөйлейміз", "Жаңадан бастаушыларға арналған бес жағдаят. Британдық айтылымды тыңдаңыз, белгіленген сөздерді қайталап, диалогқа қатысыңыз."),
    "en": ("English: speak from your first lesson", "Five everyday conversations for beginners. Listen to British English, follow the highlighted words and take a speaking part."),
}


def quote(value):
    return "'" + value.replace("'", "''") + "'"


def prepare():
    yield "BEGIN;"
    yield "SELECT pg_advisory_xact_lock(hashtext('shanraq-english-language'));"
    yield f"""INSERT INTO article_series(slug, cover_url, status, code_lang)
              VALUES ('english-language', '{COVER}', 'draft', 'english');"""
    series = "(SELECT id FROM article_series WHERE slug='english-language')"
    for lang, (title, summary) in META.items():
        yield f"""INSERT INTO article_series_i18n(series_id,lang,title,summary)
                  VALUES ({series},'{lang}',{quote(title)},{quote(summary)});"""
    for number, scene in enumerate(SCENES, 1):
        slug = quote("english-language-" + scene)
        article = f"(SELECT id FROM articles WHERE slug={slug})"
        yield f"""INSERT INTO articles(author_id,slug,original_lang,category,subcategory,cover_url,status)
                  VALUES ((SELECT id FROM auth_users WHERE email='baimurza.daulet@gmail.com'),
                          {slug},'ru','society','education','{COVER}','draft');
                  INSERT INTO article_series_items(series_id,article_id,position)
                  VALUES ({series},{article},{number * 10});"""
        for lang in META:
            suffix = "" if lang == "ru" else "-" + lang
            title, summary, body = parse(LESSONS / (scene + suffix + ".md"))
            yield f"""INSERT INTO article_translations(article_id,lang,title,summary,body_md,source,status)
                      VALUES ({article},'{lang}',{quote(title)},{quote(summary)},{quote(body)},'ai','ready');"""
    yield f"""UPDATE articles SET status='published',published_at=now()
              WHERE id IN (SELECT article_id FROM article_series_items WHERE series_id={series});
              UPDATE article_series SET status='published' WHERE id={series};
              SET CONSTRAINTS ALL IMMEDIATE;
              DO $$ BEGIN IF EXISTS (
                SELECT 1 FROM job_queue j JOIN article_series_items i
                ON i.article_id::text=j.payload->>'article_id'
                WHERE i.series_id={series} AND j.name='syndicate_telegram'
              ) THEN RAISE EXCEPTION 'School lesson queued for news'; END IF; END $$;
              COMMIT;"""


if __name__ == "__main__":
    print("\n".join(prepare()))
