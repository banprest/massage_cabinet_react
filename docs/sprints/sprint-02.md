# Спринт 2 (этап 0b) — Переезд на Go и walking skeleton на проде

**Длительность:** 2 недели (~40 ч).
**Цель спринта:** открываешь `https://<домен>/status`, и React-страница показывает «API: ok, DB: ok».
Ответ пришёл уже из **Go API**, который сходил в PostgreSQL. Фронтенд при этом не переписывался:
он работает по тому же контракту OpenAPI. Всё задеплоено через Kamal, CI зелёный.

```
Неделя 3: #17 → #19 (учёба, самая большая задача) → #20
Неделя 4: #21 → #22 → #8 → #10   (#9 — в любой момент параллельно)
```

Каждая задача — отдельный GitHub Issue, ветка и PR. Номера ниже — реальные номера issues на GitHub:
#8–#10 заведены ещё в спринте 1 и обновлены под Go; #17, #19–#22 — новые.
(#18 — PR с ADR-0003; у issues и PR на GitHub общая нумерация.)

**Как учимся Go.** Как с React: я объясняю концепцию → даю небольшой пример со ссылкой →
ты повторяешь и расширяешь → ревью. Со временем ухожу от примеров к наводящим вопросам.
Помогает постоянно спрашивать себя: «как это было в Rails и почему в Go иначе?»

---

## #17 ADR-0003: бэкенд на Go вместо Rails
> ✅ **Сделано** 2026-12-02, PR #18.

**Цель:** зафиксировать смену стека, пока свежи причины. Через год на собеседовании спросят «почему Go?», и ответ будет готов.

**Что сделать**
- `docs/adr/0003-go-backend-instead-of-rails.md` по формату из ADR-0001
- В ADR-0002 поменять статус на «Частично заменено ADR-0003 (бэкенд)». Старые ADR не переписываем, только помечаем: так видна история решений
- Сдвинуть номера будущих ADR: «Как отдаём фронтенд» → **0004**, «Аутентификация» → **0005**

**Что обязательно раскрыть**
- *Контекст:* рынок вакансий (Ruby почти нет; есть Python, PHP, Go), цель — middle Go. Что уже сделано на Rails и сколько стоит выбросить (честно: немного)
- *Альтернативы:* остаться на Rails; Python (Django / FastAPI); Go. Плюсы и минусы каждого именно для тебя и этого проекта
- *Последствия (−):* нет «рельсов». Миграции, сессии, авторизацию, фоновые задачи собираешь сам; первые этапы будут медленнее; Rails-опыт меньше помогает
- *Последствия (+):* contract-first API, один статический бинарник и маленький образ, явный код без магии, проект для резюме
- *Что не меняется:* React SPA, OpenAPI как контракт, PostgreSQL, Kamal, требования 152-ФЗ

**Критерии приёмки:** разделы «Контекст / Решение / Альтернативы / Последствия», PR на ревью.
**Чему научишься:** аргументировать смену технологии. Это частый вопрос на собеседованиях.
**Оценка:** 2 ч

---

## #19 📚 Go: основы (обучающая задача)
> ✅ **Сделано** в песочнице `~/go-sandbox`: уроки 1–10 и прототип `slots.Available` (покрытие 100 %). Факт — около 2,5 недели вместо 12–14 ч.

**Цель:** понять ментальную модель Go до того, как писать на нём проект: типы, структуры, методы, интерфейсы, ошибки как значения, слайсы, пакеты, тесты.

**Теория** (по порядку):
1. [A Tour of Go](https://go.dev/tour/): весь, кроме раздела Concurrency (его бегло). ~4–5 ч
2. [How to Write Go Code](https://go.dev/doc/code): модули, пакеты, `go test`
3. Справочник под рукой: [Go by Example](https://gobyexample.com/), [Effective Go](https://go.dev/doc/effective_go), [пакет `time`](https://pkg.go.dev/time)
4. Конспект на русском с параллелями Ruby ↔ Go: `docs/learning/go-basics.md` (напишу отдельно, как конспект по React)

**Песочница** — отдельно от проекта:
```bash
mkdir ~/go-sandbox && cd ~/go-sandbox && go mod init sandbox
```

### Упражнение: калькулятор свободных слотов
Это упрощённое ядро этапа 4. Код из упражнения потом переедет в проект, так что пиши аккуратно.
**После каждого шага — коммит.**

**Шаг 1. Интервал**
- Пакет `slots`, тип `Interval struct { Start, End time.Time }`
- Методы `Duration() time.Duration` и `Overlaps(other Interval) bool`
- Интервалы полуоткрытые: `[10:00, 11:00)` и `[11:00, 12:00)` **не** пересекаются (как `tstzrange` в Postgres по умолчанию)
- Table-driven тест на `Overlaps`: минимум 6 случаев, включая «касаются краями» и «один внутри другого»

**Шаг 2. Слоты в одном интервале**
- `func Available(work []Interval, busy []Interval, duration, buffer, step time.Duration) ([]time.Time, error)`
- Пока только один рабочий интервал, `busy` пустой: начала слотов с шагом `step`, где `start + duration + buffer <= work.End`
- Ошибка на некорректный ввод (`duration <= 0`, `step <= 0`, `End <= Start`). Используй sentinel-ошибки (`var ErrInvalidStep = errors.New(...)`), в тесте проверяй через `errors.Is`

**Шаг 3. Занятое время и несколько интервалов**
- Слот недоступен, если `[start, start+duration+buffer)` пересекается с любым `busy`
- Несколько рабочих интервалов в день; результат отсортирован
- Реши и запиши в README: `busy` уже включает буфер своей записи или нет? Оба варианта допустимы, важно объяснить

**Шаг 4. Правило «не раньше чем за 2 часа»**
- Добавь параметр `now time.Time` и `minLead time.Duration`
- Не вызывай `time.Now()` внутри функции. Почему — вопрос 4 ниже

**Шаг 5. Мини-HTTP**
- `cmd/slotsd/main.go`: `GET /slots?date=2026-11-20` → JSON-массив времён в формате RFC 3339 (данные захардкожены)
- Роутинг через `http.NewServeMux()` с паттерном `"GET /slots"`
- Тест через `net/http/httptest` без запуска реального сервера

**Бонус (по желанию)**
- Выравнивание сетки по «круглому» времени: интервал с 10:10 → первый слот 10:15, а не 10:10
- Часовой пояс: на вход дата в Europe/Moscow, внутри всё в UTC. Тест на интервал, который пересекает полночь по UTC
- Бенчмарк (`func BenchmarkAvailable(b *testing.B)`) на день с 30 записями

**Ограничения:** только стандартная библиотека; `gofmt -l .` ничего не выводит; `go vet ./...` чистый; покрытие ≥ 90 % (`go test -cover ./...`).

**Критерии приёмки**
- Репозиторий `go-sandbox` на GitHub (или ветка, как удобнее), коммит на каждый шаг; пришли ссылку на ревью
- В README ответы своими словами (2–5 предложений на вопрос):
  1. Чем ресивер-значение (`func (i Interval)`) отличается от ресивера-указателя (`func (i *Interval)`)? Что выбрал для `Interval` и почему?
  2. Почему в Go ошибки — это значения, а не исключения? Сравни с `raise`/`rescue` в Ruby: что лучше видно в коде, а что хуже?
  3. Что происходит при `append`, когда у слайса кончилась ёмкость? Почему из-за этого опасно хранить слайс, который вернула чужая функция?
  4. Почему `now` передаётся параметром, а не вызывается `time.Now()` внутри?
  5. Интерфейсы в Go реализуются неявно. Чем это похоже на утиную типизацию в Ruby и чем отличается?
  6. Зачем хранить время в UTC, если пользователи в Москве?

**Чему научишься:** синтаксис и идиомы Go, `time`, ошибки, слайсы, table-driven тесты, первые шаги в `net/http`.
**Ruby ↔ Go:** `struct` + методы ≈ класс без наследования. Вместо наследования — встраивание (embedding) и маленькие интерфейсы. Нет `nil`-магии и `method_missing`: всё, что вызывается, видно в коде.
**Ссылки:** [A Tour of Go](https://go.dev/tour/) · [Go by Example](https://gobyexample.com/) · [Effective Go](https://go.dev/doc/effective_go) · [Table-driven tests](https://go.dev/wiki/TableDrivenTests) · [Errors are values](https://go.dev/blog/errors-are-values) · [Go Slices: usage and internals](https://go.dev/blog/slices-intro) · [Routing enhancements in Go 1.22](https://go.dev/blog/routing-enhancements) · [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments)
**Оценка:** 12–14 ч (~5 ч теория, ~7–9 ч упражнение)

> 💡 Если захочется книгу: [Let's Go](https://lets-go.alexedwards.net/) Алекса Эдвардса (платная) — лучший пошаговый разбор веб-приложения на чистом `net/http`. Не обязательна, но очень близка к нашему проекту.

---

## #20 Контракт API — в корень монорепо
**Цель:** OpenAPI перестаёт быть артефактом Rails и становится **первоисточником**, общим для фронта и бэка.

**Что сделать**
- Перенести `backend/swagger/v1/openapi.yaml` → `api/openapi.yaml`
- Добавить `operationId: getHealth` (из него `oapi-codegen` сделает имя метода в Go)
- Оставить версию `openapi: 3.0.x`: `oapi-codegen` пока не поддерживает 3.1
- `frontend/package.json`: скрипт `api:types` читает `../api/openapi.yaml`
- Проверить спеку линтером: `npx @redocly/cli lint api/openapi.yaml`
- Короткий `api/README.md`: спеку правим руками, затем перегенерируем типы для фронта и бэка

**Критерии приёмки:** `npm run api:types` даёт тот же `schema.d.ts` (diff пустой), линтер без ошибок.
**Чему научишься:** contract-first против code-first.
**Rails ↔ Go:** в rswag спека **выводилась из тестов**: сначала код, потом документ. Теперь наоборот: сначала документ, из него генерируется код для обеих сторон. В PR напиши 2–3 плюса и минуса каждого подхода.
**Ссылки:** [OpenAPI Specification 3.0](https://spec.openapis.org/oas/v3.0.3) · [Redocly CLI lint](https://redocly.com/docs/cli/commands/lint)
**Оценка:** 1,5 ч

---

## #21 Go-каркас бэкенда (Rails уходит)
**Цель:** бэкенд на Go запускается одной командой, линтеры и тесты на месте. Это аналог задачи #3 из спринта 1.

**Что сделать**
- Сохранить Rails-версию: `git tag rails-skeleton && git push --tags`. Затем удалить Rails из `backend/` (`git rm`). Код останется в истории и в теге
- `go mod init github.com/<ты>/massage_cabinet_react/backend`, в `go.mod` — `go 1.27`
- Структура — **предложение, обсудим в PR**:
  ```
  backend/
    cmd/server/main.go     # точка входа: конфиг → пул БД → роутер → сервер
    internal/config/       # чтение переменных окружения
    internal/httpapi/      # хендлеры, middleware, сгенерированный код
    migrations/            # SQL-миграции goose
    Makefile
  ```
  Почему `internal/`? Прочитай [Organizing a Go module](https://go.dev/doc/modules/layout) и ответь в PR
- Конфиг из env (`DATABASE_URL`, `PORT`, `APP_ENV`): при отсутствии обязательной переменной падаем сразу с понятной ошибкой. Добавить `.env.example`
- Логи через `log/slog`: текст в development, JSON в production
- `pgxpool` + `Ping` при старте (с таймаутом через `context.WithTimeout`)
- `GET /up` → `200 ok` **без** обращения к БД (liveness-проверка для kamal-proxy)
- Таймауты `http.Server` (`ReadHeaderTimeout` и др.) — зачем они, спроси у `gosec`
- Graceful shutdown: `signal.NotifyContext` + `server.Shutdown(ctx)`
- goose: первая миграция включает расширение `btree_gist`. Оно понадобится на этапе 3 для exclusion constraint с `master_id WITH =`. У миграции обязательно есть `Down`
- Инструменты через `go get -tool` (goose, позже oapi-codegen) и запуск через `go tool ...`
- `golangci-lint` v2: `.golangci.yml` с `errcheck`, `govet`, `staticcheck`, `gosec`, `unused`, форматтеры `gofmt` и `goimports`
- `Makefile`: `run`, `test`, `lint`, `generate`, `migrate-up`, `migrate-down`
- Порт по умолчанию — 3000, чтобы Vite-proxy фронта не пришлось менять
- README: раздел «Бэкенд» и строка «Стек»

**Критерии приёмки:** `docker compose up -d && make migrate-up && make test && make lint && make run` — всё зелёное, `curl localhost:3000/up` → `ok`; `make migrate-down` откатывает миграцию; Ctrl+C завершает сервер без ошибок в логе.
**Чему научишься:** модули и пакеты, сборка приложения «руками» (то, что Rails делал за тебя), `context`, жизненный цикл сервера.
**Rails ↔ Go:** `config/database.yml` + `Rails.application.config` → одна функция `config.Load()`; `bin/rails server` → `make run`; `rake db:migrate` → `goose up`; Puma и его graceful restart → 15 строк в `main.go`, которые ты пишешь и понимаешь сам.
**Ссылки:** [Organizing a Go module](https://go.dev/doc/modules/layout) · [pgx](https://github.com/jackc/pgx) · [goose](https://github.com/pressly/goose) · [log/slog](https://go.dev/blog/slog) · [http.Server.Shutdown](https://pkg.go.dev/net/http#Server.Shutdown) · [golangci-lint](https://golangci-lint.run/) · [The complete guide to Go net/http timeouts](https://blog.cloudflare.com/the-complete-guide-to-golang-net-http-timeouts/)
**Оценка:** 6 ч

> 💡 Вопрос до старта: почему в Go-сообществе не принято брать «большой» фреймворк вроде Gin или Echo, и почему мы берём стандартный `net/http`? Обсудим.

---

## #22 Health-эндпоинт по контракту (oapi-codegen)
**Цель:** первый эндпоинт, реализованный по спеке. Фронтенд работает с Go **без изменений в коде**.

**Что сделать**
- Конфиг `oapi-codegen`: `models`, `std-http-server`, `strict-server`; результат — `internal/httpapi/api.gen.go` (не редактируется руками)
- Директива `//go:generate go tool oapi-codegen -config ... ../../../api/openapi.yaml`, цель `make generate`
- Реализовать сгенерированный `StrictServerInterface`: метод `GetHealth` → 200 или 503 со схемой `Health`
- Проверка БД через маленький интерфейс, объявленный **там, где он используется**:
  ```go
  type Pinger interface{ Ping(ctx context.Context) error }
  ```
  Unit-тест с фейковым `Pinger` (ok и ошибка) + интеграционный тест с реальной Postgres из `compose.yml`
- Таймаут проверки БД 1–2 с: не даём зависшей базе подвесить health-эндпоинт
- `version`: подставляется при сборке (`-ldflags "-X ..."`); локально `dev`. Почему не `debug.ReadBuildInfo()`? Подсказка: что будет в Docker без `.git`
- Оставить `/up` из #21 и объяснить в PR разницу (так же, как в задаче #4 про Rails)

**Критерии приёмки**
- При запущенном Go-сервере `/status` на фронте показывает «API: ok, DB: ok»; при остановленной Postgres — 503 и состояние ошибки на фронте
- Если поменять поле в `api/openapi.yaml` и запустить `make generate`, **Go не компилируется**, пока не поправишь код (симметрично проверке TypeScript из #7)
- `make test && make lint` зелёные

**Чему научишься:** кодогенерация (`go generate`), интерфейсы в стиле Go («принимай интерфейсы, возвращай структуры»), dependency injection без фреймворка.
**Rails ↔ Go:** в Rails зависимость от БД была глобальной (`ActiveRecord::Base.connection`). В Go хендлер получает её явно через структуру: `type Server struct { db Pinger }`. Поэтому тест подставляет фейк без моков и `stub`.
**Ссылки:** [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen) · [go generate](https://go.dev/blog/generate) · [Go Proverbs](https://go-proverbs.github.io/) (особенно про маленькие интерфейсы)
**Оценка:** 4 ч

---

## #8 CI в GitHub Actions (перенесено из спринта 1, переделано под Go)
**Цель:** ни один PR не сломает `main` незаметно.

**Что сделать**
- `.github/workflows/ci.yml` в корне
- Job `backend`: `actions/setup-go` (`go-version-file: backend/go.mod`), сервис PostgreSQL, миграции, `go test -race ./...`, `golangci-lint-action`, `govulncheck ./...`
- Job `frontend`: `npm ci`, `lint`, `typecheck`, `test`, `build`
- Проверка свежести сгенерированного кода с обеих сторон: `make generate` и `npm run api:types`, затем `git diff --exit-code`
- Фильтр по путям: `frontend/**` гоняет фронт, `backend/**` — бэк, `api/**` — оба
- Branch protection: обязательный зелёный CI

> 💡 Ловушка: если сделать фильтр через `on: paths` и пометить job как обязательный, PR, который этот job не запустил, застрянет в ожидании. Разберись, как это обходят (одна workflow с job-фильтром, например `dorny/paths-filter`), и объясни выбор в PR.

**Критерии приёмки:** PR с упавшим тестом нельзя смёрджить; PR, меняющий только `docs/`, не блокируется.
**Чему научишься:** GitHub Actions — jobs, services, кэш модулей Go и npm, path filters.
**Ссылки:** [actions/setup-go](https://github.com/actions/setup-go) · [golangci-lint-action](https://github.com/golangci/golangci-lint-action) · [govulncheck](https://go.dev/doc/security/vuln/) · [Service containers: PostgreSQL](https://docs.github.com/en/actions/use-cases-and-examples/using-containerized-services/creating-postgresql-service-containers) · [dorny/paths-filter](https://github.com/dorny/paths-filter)
**Оценка:** 4 ч

---

## #9 Подготовка VPS и домен (перенесено из спринта 1)
Без изменений: смена бэкенда на сервер не влияет. Текст задачи — в `sprint-01.md`, #9.
**Оценка:** 3 ч

---

## #10 Деплой через Kamal + ADR-0004 (перенесено из спринта 1, переделано под Go)
**Цель:** walking skeleton живёт на проде по HTTPS. Главная задача спринта.

**Сначала решение (ADR-0004 «Как отдаём фронтенд»):**
- **A.** Go-бинарник **встраивает** собранный `dist/` через пакет `embed` и сам отдаёт статику; все не-API GET-пути → `index.html`. Один контейнер, один бинарник, один origin
- **B.** Фронт в отдельном контейнере (nginx), маршрутизация в kamal-proxy по пути
- **C.** Фронт на CDN или статическом хостинге, API на поддомене

Я по-прежнему рекомендую **A**: один origin — значит, cookie и CSRF без CORS, а в Go это ещё и проще, чем было в Rails. Но решение за тобой, после сравнения в ADR.

**Что сделать (для варианта A)**
- Пакет `internal/web`: `//go:embed all:dist` + SPA fallback. Подумай, как собрать бэкенд локально, когда `dist/` ещё нет
- Multi-stage `Dockerfile` **в корне** (контексту нужны и `frontend/`, и `backend/`): стадия Node собирает фронт → стадия Go собирает статический бинарник (`CGO_ENABLED=0`, `-trimpath`, версия через `-ldflags`) → финальный образ `gcr.io/distroless/static-debian12:nonroot`
- Часовые пояса в distroless: импорт `time/tzdata` (зачем — проверь, что сломается без него)
- Миграции на проде — реши в ADR: при старте приложения (с advisory lock) или отдельной командой `server migrate` через hook Kamal
- `config/deploy.yml` и `.kamal/secrets` в корне: сервер, `proxy` с `host`, `ssl: true`, `healthcheck` на `/up`, `app_port: 3000`; PostgreSQL как accessory **с volume**
- Секреты: `DATABASE_URL`, пароль БД (без коммита значений). `RAILS_MASTER_KEY` больше не нужен
- Registry: GitHub Container Registry (ghcr.io)
- `kamal setup`, затем `kamal deploy`
- Опционально: деплой из GitHub Actions по merge в `main`

**Критерии приёмки:** `https://<домен>/status` → «API: ok, DB: ok»; `https://<домен>/up` → 200; после рестарта сервера данные БД на месте; в README раздел «Деплой» с размером образа (сравни с Rails-образом — хорошая цифра для портфолио).
**Чему научишься:** `embed`, статическая сборка Go, distroless-образы, Kamal 2 (proxy, accessories, secrets).
**Rails ↔ Go:** Rails-образу нужны Ruby, гемы, системные библиотеки и Thruster. Go-образ — это один файл плюс сертификаты. Kamal при этом тот же: ему всё равно, что внутри контейнера.
**Ссылки:** [embed](https://pkg.go.dev/embed) · [time/tzdata](https://pkg.go.dev/time/tzdata) · [distroless](https://github.com/GoogleContainerTools/distroless) · [Docker multi-stage builds](https://docs.docker.com/build/building/multi-stage/) · [Kamal docs](https://kamal-deploy.org/docs/) · [Kamal proxy](https://kamal-deploy.org/docs/configuration/proxy/) · [Kamal accessories](https://kamal-deploy.org/docs/configuration/accessories/)
**Оценка:** 8 ч

---

## Итог спринта — демо и ретро
- Демо: открыть сайт с телефона, показать `/status`; сделать PR с изменением в спеке → CI ловит устаревшие типы → поправить → merge → деплой
- Ретро (письменно, 3 пункта): что получилось, что было сложно в Go, что улучшить. Отдельно: сколько часов фактически ушло на #19 и #21 — по этим цифрам пересчитаем roadmap
