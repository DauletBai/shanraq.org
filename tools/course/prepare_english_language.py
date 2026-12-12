"""Print an atomic publication or update of the English speaking course."""
from pathlib import Path

from publish import parse

ROOT = Path(__file__).resolve().parents[2]
LESSONS = ROOT / "course/lessons/english-language"
COVER = "/static/covers/school/english-language/speaking.webp"
SCENES = ("01-hello", "02-again", "03-cafe", "04-route", "05-meeting",
          "06-morning", "07-timetable", "08-lunch", "09-borrow", "10-club",
          "11-plans", "12-bus", "13-tickets", "14-rain", "15-interview",
          "16-bag", "17-desk", "18-last", "19-office", "20-found",
          "21-list", "22-fruit", "23-price", "24-swap", "25-change")
META = {
    "ru": ("Английский язык: говорим с первого урока", "Курс для тех, кто начинает говорить по-английски. Вы научитесь знакомиться, просить о помощи и договариваться о встрече. Для начала достаточно уметь прочитать своё имя латиницей. Сначала разберите смысл фраз, затем прослушайте два голоса и ответьте за B своими словами. Слушайте британскую и американскую речь. Главное — понять собеседника и суметь ответить. Менять свой акцент не обязательно."),
    "kz": ("Ағылшын тілі: алғашқы сабақтан бастап сөйлейміз", "Бұл курс ағылшынша енді сөйлей бастағандарға арналған. Сіз танысуды, көмек сұрауды және кездесу жайлы келісуді үйренесіз. Бастау үшін өз атыңызды латын әрпімен оқи алсаңыз жеткілікті. Алдымен тіркестердің мағынасын түсініп алыңыз. Содан соң екі дауысты тыңдап, B рөлінде өз сөзіңізбен жауап беріңіз. Британдық және америкалық айтылымды тыңдаңыз. Ең маңыздысы — әңгімелесушіні түсініп, жауап бере алу. Акцентіңізді өзгерту міндетті емес."),
    "en": ("English: speak from your first lesson", "This course helps beginners introduce themselves, ask for help and arrange a meeting. You can start if you can recognise your name in Latin letters. First explore what the phrases mean. Then listen to two voices and answer as speaker B in your own words. Listen to British and American speakers. Aim to understand and be understood. You can keep your own accent."),
}


def quote(value):
    return "'" + value.replace("'", "''") + "'"


def prepare():
    yield "BEGIN;"
    yield "SELECT pg_advisory_xact_lock(hashtext('shanraq-english-language'));"
    yield f"""INSERT INTO article_series(slug, cover_url, status, code_lang)
              VALUES ('english-language', '{COVER}', 'draft', 'english') ON CONFLICT (slug) DO NOTHING;"""
    series = "(SELECT id FROM article_series WHERE slug='english-language')"
    yield f'''DO $$ BEGIN
        IF NOT EXISTS (SELECT 1 FROM article_series WHERE id={series} AND code_lang='english') THEN
            RAISE EXCEPTION 'English course slug belongs to another subject';
        END IF;
    END $$;'''
    for lang, (title, summary) in META.items():
        yield f"""INSERT INTO article_series_i18n(series_id,lang,title,summary)
                  VALUES ({series},'{lang}',{quote(title)},{quote(summary)})
                  ON CONFLICT(series_id,lang) DO UPDATE SET title=EXCLUDED.title,summary=EXCLUDED.summary;"""
    for number, scene in enumerate(SCENES, 1):
        slug = quote("english-language-" + scene)
        article = f"(SELECT id FROM articles WHERE slug={slug})"
        yield f"""DO $$ BEGIN
              IF EXISTS (SELECT 1 FROM articles WHERE slug={slug}) AND NOT EXISTS (
                SELECT 1 FROM articles a JOIN article_series_items i ON i.article_id=a.id
                JOIN auth_users u ON u.id=a.author_id WHERE a.slug={slug} AND i.series_id={series}
                AND u.email='baimurza.daulet@gmail.com' AND i.position={number * 10}
              ) THEN RAISE EXCEPTION 'Existing lesson does not match course, author or position'; END IF;
              END $$;"""
        yield f"""INSERT INTO articles(author_id,slug,original_lang,category,subcategory,cover_url,status)
                  VALUES ((SELECT id FROM auth_users WHERE email='baimurza.daulet@gmail.com'),
                          {slug},'ru','society','education','{COVER}','draft') ON CONFLICT(slug) DO NOTHING;
                  INSERT INTO article_series_items(series_id,article_id,position)
                  VALUES ({series},{article},{number * 10}) ON CONFLICT(series_id,article_id) DO NOTHING;"""
        for lang in META:
            suffix = "" if lang == "ru" else "-" + lang
            title, summary, body = parse(LESSONS / (scene + suffix + ".md"))
            yield f"""INSERT INTO article_translations(article_id,lang,title,summary,body_md,source,status)
                      VALUES ({article},'{lang}',{quote(title)},{quote(summary)},{quote(body)},'ai','ready')
                      ON CONFLICT(article_id,lang) DO UPDATE SET title=EXCLUDED.title,summary=EXCLUDED.summary,
                      body_md=EXCLUDED.body_md,status='ready',updated_at=now()
                      WHERE (article_translations.title,article_translations.summary,article_translations.body_md,article_translations.status)
                         IS DISTINCT FROM (EXCLUDED.title,EXCLUDED.summary,EXCLUDED.body_md,EXCLUDED.status);"""
    yield f"""UPDATE articles SET status='published',published_at=now()
              WHERE status='draft' AND slug IN ({", ".join(quote("english-language-" + scene) for scene in SCENES)})
              AND id IN (SELECT article_id FROM article_series_items WHERE series_id={series});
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
