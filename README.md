# Возрождение

Сайт массажного кабинета для записи и личного кабинета клиента и удобство мастера

## Возможности (план)

- Онлайн-запись на свободное время мастера
- Личный кабинет клиента: мои записи, отмена, история визитов
- Кабинет мастера: расписание, база клиентов, подтверждение записей
- Напоминания о записи в Telegram и по email
- Отзывы клиентов

## Стек

Go 1.27, PostgreSQL 18, pgx и Goose / React + TypeScript, React Router, Vitest / Docker Compose для локальной базы, GitHub Actions, Kamal 2

## Документация

[CLAUDE.md](CLAUDE.md), [docs/roadmap.md](docs/roadmap.md)

## Запуск для разработки

### Требования

- Go (версия указана в `backend/go.mod`) и Make
- `golangci-lint` v2 с поддержкой Go 1.27 для проверки бэкенда
- Node.js (версия — `frontend/.nvmrc`, удобно через nvm: `nvm use`)
- Docker (для PostgreSQL)

### Бэкенд

Из корня репозитория запусти PostgreSQL и дождись статуса `healthy`.

```bash
docker compose up -d db
docker compose ps db
```

Перейди в `backend/` и задай адрес локальной базы. В примере указан порт `5433`, который Docker Compose открывает на компьютере. Остальные настройки перечислены в [backend/.env.example](backend/.env.example).

```bash
cd backend
export DATABASE_URL='postgres://postgres:postgres@localhost:5433/postgres?sslmode=disable'
make migrate-up
make run
```

Во втором терминале проверь `curl -i http://localhost:3000/up`. Ожидается статус `200 OK` и тело `ok`. Чтобы остановить сервер, нажми Ctrl+C в терминале запуска.

Из `backend/` можно запустить тесты через `make test` и анализ кода через `make lint`. Для отката последней миграции в локальной БД используй `make migrate-down` в терминале, где задан `DATABASE_URL`.

### Фронтенд

```bash
cd ~/massage_cabinet_react/frontend
nvm use
npm install
npm run dev
```

В режиме разработки Vite проксирует запросы к `/api` на `http://localhost:3000`. В текущем Go-каркасе доступна проверка `GET /up`. Контрактный эндпоинт `GET /api/v1/health` появится в задаче #22.

### Проверки фронтенда

| Команда                | Что делает                                                                           |
| ---------------------- | ------------------------------------------------------------------------------------ |
| `npm run lint`         | проверка линтера и поиск подозрительного кода                                        |
| `npm run typecheck`    | проверка типов                                                                       |
| `npm test`             | запуск тестов                                                                        |
| `npm run format`       | команда для поддержки единого стиля в проекте выравнивает отступы правит стиль и т.д |
| `npm run build`        | проверяет типы и собирает приложение в dist/                                         |
| `npm run format:check` | проверка которая показывает расхожение в стиле                                       |
