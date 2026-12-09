-- +goose Up
UPDATE shop_products
SET cover_url = '/static/shop/go-book-sample/0.21.0-sample/read/cover/go-book-dmk.jpg',
    summary_ru = 'Практическая книга по Go. Один проект: от первой программы до магазина цифровых книг.',
    summary_kz = 'Go тілін тәжірибе арқылы үйрететін кітап. Бір жоба: алғашқы бағдарламадан электронды кітап дүкеніне дейін.',
    summary_en = 'A practical guide to Go. One project, from your first program to a digital bookshop.',
    body_ru = $ru$Как перейти от изучения языка программирования к созданию собственного приложения? Эта книга предлагает пройти путь от первой программы на Go до учебного интернет-магазина цифровых книг.

На протяжении книги читатель постепенно развивает один проект: создаёт каталог, добавляет регистрацию и оформление заказов, разбирается с обработкой платежных событий и выдачей электронных изданий. Каждый новый инструмент появляется тогда, когда он нужен проекту, а небольшие эксперименты и задания помогают закрепить материал.

В книге рассматриваются основы Go, работа с файлами, JSON и SQLite, HTTP-сервер и шаблоны. По мере развития магазина читатель изучает проверку прав доступа, повторные запросы, горутины и каналы, тестирование, резервное копирование и подготовку к развёртыванию. Платежи моделируются в учебной среде: реальные деньги не списываются.

Бесплатный фрагмент включает предисловие и главы 1–12 из 42. В них вы дойдёте до HTTP-каталога с HTML-шаблонами и сможете выполнить 18 небольших опытов. Фрагмент доступен онлайн и в форматах PDF, EPUB и HTML.$ru$,
    body_kz = $kz$Бағдарламалау тілін үйренуден өз қосымшаңды жасауға қалай өтуге болады? Бұл кітап Go тіліндегі алғашқы бағдарламадан электронды кітап сататын оқу дүкеніне дейінгі жолды көрсетеді.

Оқырман бір жобаны біртіндеп дамытады: каталог құрады, тіркелу мен тапсырыс беруді қосады, төлем оқиғаларын өңдеуді және электронды басылымды сатып алушыға беруді үйренеді. Әр құрал жобаға қажет болған сәтте енгізіледі. Шағын тәжірибелер мен тапсырмалар материалды бекітуге көмектеседі.

Кітапта Go негіздері, файлдар, JSON және SQLite, HTTP сервері мен шаблондар қарастырылады. Дүкен дамыған сайын оқырман қол жеткізу құқықтарын тексеруді, қайталанған сұрауларды өңдеуді, горутиналар мен арналарды, тестілеуді, сақтық көшірме жасауды және қолданбаны іске қосуды үйренеді. Төлемдер оқу ортасында модельденеді, нақты ақша алынбайды.

Орыс тіліндегі тегін үзіндіге алғысөз және 42 тараудың алғашқы 12-сі кіреді. Оқырман HTML шаблондары бар HTTP каталогын жасап, 18 шағын тәжірибе орындай алады. Үзіндіні онлайн оқуға немесе PDF, EPUB және HTML пішімінде жүктеуге болады.$kz$,
    body_en = $en$How do you get from learning a programming language to building an application of your own? This book takes you from your first Go program to a working practice shop for digital books.

You develop one project throughout the book. You build a catalogue, add registration and checkout, then learn how to handle payment events and deliver electronic editions. Each tool appears when the project needs it. Small experiments and exercises give you a chance to try it for yourself.

The book covers Go fundamentals, files, JSON and SQLite, an HTTP server and templates. As the shop grows, you explore access control, repeated requests, goroutines and channels, testing, backups and deployment. Payments are simulated in the learning environment. No real money changes hands.

The Russian sample includes the preface and the first 12 of 42 chapters. It takes you as far as an HTTP catalogue with HTML templates and includes 18 small experiments. Read online or download the PDF, EPUB or HTML edition.$en$,
    updated_at = now()
WHERE slug = 'go-book';

-- +goose Down
-- Retain the current publisher information when rolling back the application.
SELECT 1;
