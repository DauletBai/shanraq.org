-- +goose Up
UPDATE article_translations t
SET body_md = replace(t.body_md, copy.old_text, copy.new_text)
FROM articles a, (VALUES
    ('sql-s-nulya-kurs-semeinyi-byudzhet', 'ru', 'Регистрация для чтения и выполнения уроков не нужна. Учётная запись понадобится, если вы захотите обсуждать материал, задавать вопросы или оставлять замечания в комментариях.', 'Первые 3 урока открыты без регистрации. Для доступа ко всем урокам достаточно бесплатного аккаунта с подтверждённым email. Рассылка добровольна.'),
    ('sql-s-nulya-kurs-semeinyi-byudzhet', 'kz', 'Оқуды [SQL курсының картасынан](/course/sql?lang=kz) бастауға, ал қысқа тәжірибе үшін [SQL зертханасын](/static/course/sql/lab.html?lang=kz) ашуға болады. Сабақтарды оқу және орындау үшін тіркелу қажет емес. Материалды талқылау, сұрақ қою немесе пікір қалдыру үшін тіркелгі қажет болады.', 'Алғашқы 3 сабақ тіркелусіз ашық. Электрондық поштасы расталған тегін аккаунт барлық сабақты ашады. Хат таратуға жазылу ерікті.'),
    ('sql-s-nulya-kurs-semeinyi-byudzhet', 'en', 'Start with the [SQL course map](/course/sql?lang=en), or open the [browser SQL lab](/static/course/sql/lab.html?lang=en) for a quick exercise. Registration is not required to read the lessons or run the examples. An account is useful for discussing the material, asking questions, and leaving feedback in the comments.', 'The first 3 lessons are open to everyone. A free account with a verified email address unlocks every lesson. The newsletter is optional.'),
    ('besplatnyy-kurs-python-dlya-nachinayushchikh', 'ru', 'Первые 20% уроков открыты всем. Для продолжения нужен бесплатный аккаунт с подтверждённым email. Рассылка добровольна. Учётная запись пригодится тем, кто хочет обсуждать материал и задавать вопросы в комментариях. Сам курс остаётся открытым и бесплатным.', 'Первые 11 уроков открыты без регистрации. Для доступа ко всем урокам достаточно бесплатного аккаунта с подтверждённым email. Рассылка добровольна.'),
    ('besplatnyy-kurs-python-dlya-nachinayushchikh', 'kz', 'Сабақтарды оқу және тапсырмаларды орындау үшін тіркелу қажет емес. Материалды талқылап, пікірлерде сұрақ қойғысы келетіндерге тіркелгі пайдалы. Курстың өзі ашық әрі тегін болып қала береді.', 'Алғашқы 11 сабақ тіркелусіз ашық. Электрондық поштасы расталған тегін аккаунт барлық сабақты ашады. Хат таратуға жазылу ерікті.'),
    ('besplatnyy-kurs-python-dlya-nachinayushchikh', 'en', 'No account is required to read the lessons or complete the exercises. An account is useful for learners who want to discuss the material and ask questions in the comments. The course itself remains open and free of charge.', 'The first 11 lessons are open to everyone. A free account with a verified email address unlocks every lesson. The newsletter is optional.')
) AS copy(slug, lang, old_text, new_text)
WHERE a.id = t.article_id AND a.slug = copy.slug AND t.lang = copy.lang
  AND strpos(t.body_md, copy.old_text) > 0;

-- +goose Down
SELECT 1;
