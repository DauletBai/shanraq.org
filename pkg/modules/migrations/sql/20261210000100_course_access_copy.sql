-- +goose Up
-- Older SQL installs used dense positions, including 1..9 (front matter
-- in the shared reader). Go inserted two ordinary lessons at 272 and 274.
WITH course AS (
    SELECT series_id FROM article_series_items JOIN article_series s ON s.id = series_id
    WHERE s.slug = 'sql' GROUP BY series_id HAVING min(position) = 1 AND max(position) = 13 AND count(*) = 13
)
UPDATE article_series_items i SET position = i.position * 10 FROM course WHERE i.series_id = course.series_id;

WITH ordered AS (
    SELECT i.series_id, i.article_id, row_number() OVER (ORDER BY i.position, i.article_id) * 10 AS pos
    FROM article_series_items i JOIN article_series s ON s.id = i.series_id
    WHERE s.slug = 'go' AND i.position >= 10 AND EXISTS (
        SELECT 1 FROM article_series_items old JOIN articles a ON a.id = old.article_id
        WHERE old.series_id = s.id AND old.position = 272 AND a.slug = 'go-sql-birinshi-keste'
    )
)
UPDATE article_series_items i SET position = ordered.pos FROM ordered
WHERE i.series_id = ordered.series_id AND i.article_id = ordered.article_id AND i.position <> ordered.pos;

-- Keep editorial changes intact: replace only obsolete access statements.
-- +goose StatementBegin
DO $$
DECLARE
    wording record;
BEGIN
    FOR wording IN SELECT * FROM (VALUES
    ('Ничего из текста за регистрацией не спрятано: уроки читаются без неё. Она нужна для другого.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('Курс бесплатный: все уроки открыты, без регистрации и оплаты.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('Для чтения и выполнения заданий регистрация не нужна.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('Для чтения регистрация не нужна.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('Весь текст открыт всегда, на казахском, русском и английском, без регистрации и без оплаты — как и курс по Go.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('Для чтения и выполнения уроков регистрация не нужна.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('Регистрация для чтения не нужна.', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна.'),
    ('None of the text is hidden behind it: the lessons read without one. It is there for something else.', 'The first 20% of lessons are open to everyone. Continue with a free account and verified email. The newsletter is optional.'),
    ('The course is free: every lesson is open, with no registration and no payment.', 'The first 20% of lessons are open to everyone. Continue with a free account and verified email. The newsletter is optional.'),
    ('Reading and doing the exercises requires no account.', 'The first 20% of lessons are open to everyone. Continue with a free account and verified email. The newsletter is optional.'),
    ('Reading needs no account.', 'The first 20% of lessons are open to everyone. Continue with a free account and verified email. The newsletter is optional.'),
    ('The whole text is open always, in Kazakh, Russian and English, with no account and no payment — like the Go course.', 'The first 20% of lessons are open to everyone. Continue with a free account and verified email. The newsletter is optional.'),
    ('Мәтіннің ешбір бөлігі тіркеудің артында жасырылмаған: сабақтар онсыз да оқылады. Ол басқа нәрсе үшін керек.', 'Алғашқы 20% сабақ бәріне ашық. Жалғастыру үшін электрондық поштасы расталған тегін аккаунт қажет. Хат таратуға жазылу ерікті.'),
    ('Курс тегін: барлық сабақ ашық, тіркелусіз және төлемсіз.', 'Алғашқы 20% сабақ бәріне ашық. Жалғастыру үшін электрондық поштасы расталған тегін аккаунт қажет. Хат таратуға жазылу ерікті.'),
    ('Оқу және тапсырма орындау үшін тіркелу қажет емес.', 'Алғашқы 20% сабақ бәріне ашық. Жалғастыру үшін электрондық поштасы расталған тегін аккаунт қажет. Хат таратуға жазылу ерікті.'),
    ('Оқу үшін тіркелу керек емес.', 'Алғашқы 20% сабақ бәріне ашық. Жалғастыру үшін электрондық поштасы расталған тегін аккаунт қажет. Хат таратуға жазылу ерікті.'),
    ('Бүкіл мәтін әрқашан ашық: қазақ, орыс және ағылшын тілдерінде, тіркеусіз де, төлемсіз де — Go курсындағыдай.', 'Алғашқы 20% сабақ бәріне ашық. Жалғастыру үшін электрондық поштасы расталған тегін аккаунт қажет. Хат таратуға жазылу ерікті.'),
    ('Курс написан целиком, читать можно без регистрации и без оплаты.', 'Курс издан целиком и бесплатен.'),
    ('The course is written in full, and reading it needs neither an account nor a payment.', 'The entire course is available free of charge.'),
    ('Курс толық жазылған, оқу үшін тіркелудің де, төлемнің де қажеті жоқ.', 'Курс толық жазылған және тегін.'),
    ('Без регистрации и без оплаты, на трёх языках.', 'Бесплатно на трёх языках.'),
    ('No account, no payment, in three languages.', 'Free in three languages.'),
    ('Тіркеусіз әрі төлемсіз, үш тілде.', 'Үш тілде тегін.'),
    ('Все уроки открыты: бесплатно и без регистрации.', 'Обучение бесплатно.'),
    ('Барлық сабақ ашық: тегін және тіркелусіз.', 'Оқу тегін.'),
    ('Every lesson is open: free, no sign-up.', 'Learning is free.'),
    ('Все 30 уроков открыты.', 'В курсе 30 уроков.'),
    ('30 сабақтың бәрі ашық.', 'Курста 30 сабақ бар.'),
    ('All 30 lessons are open.', 'The course has 30 lessons.'),
    ('Весь курс бесплатный; регистрация для чтения не нужна.', 'Весь курс бесплатный.'),
    ('Курс толық тегін, оқу үшін тіркелу қажет емес.', 'Курс толық тегін.'),
    ('The entire course is free; reading needs no account.', 'The entire course is free.')
    ) AS copy(old_text, new_text)
    LOOP
        UPDATE article_series_i18n SET summary = replace(summary, wording.old_text, wording.new_text)
        WHERE strpos(summary, wording.old_text) > 0;
        UPDATE article_translations
        SET body_md = replace(body_md, wording.old_text, wording.new_text),
            summary = replace(summary, wording.old_text, wording.new_text)
        WHERE strpos(body_md, wording.old_text) > 0 OR strpos(summary, wording.old_text) > 0;
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- Leave current editorial text intact on rollback.
SELECT 1;
