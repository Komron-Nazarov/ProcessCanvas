# ProcessCanvas

**Русский · [English summary](#english-summary)**

ProcessCanvas — редактор бизнес-процессов для менеджеров, аналитиков и небольших команд. Процесс рисуется схемой, а затем запускается: задачи идут по шагам, у каждой есть ответственный и срок, действия пишутся в журнал.

**Статус:** в разработке, версия 0.1.0. Живая версия: [processcanvas.vercel.app](https://processcanvas.vercel.app).

<p align="center">
  <img src="docs/screenshots/editor.png" alt="Редактор процесса: шаблон согласования закупки" width="760">
</p>
<p align="center">
  <img src="docs/screenshots/run.png" alt="Пошаговый запуск процесса" width="760">
</p>

## Возможности

- редактор с блоками Start, Task, Approval, Condition и End, undo/redo и горячими клавишами;
- проверка схемы и пошаговая симуляция;
- рабочие запуски: текущий шаг, ответственный, срок, ветки Yes/No, комментарии и журнал;
- раздел «Работа» с активными, завершёнными и просроченными запусками;
- гостевой режим без регистрации, данные хранятся в браузере;
- аккаунт с серверным сохранением, контрольными точками и восстановлением версий;
- черновик при потере сети и выбор версии при конфликте;
- импорт и экспорт в JSON, шаблоны закупки, отпуска и приёма сотрудника;
- русский и английский интерфейс, светлая и тёмная темы, версия для телефона.

## Архитектура

```text
Browser
  └─ Next.js 15 / React 19 / TypeScript
       ├─ React Flow + Zustand
       ├─ localStorage + offline recovery draft
       └─ /api/* reverse proxy
            └─ Go 1.24 / net/http
                 ├─ auth + HttpOnly sessions
                 ├─ workspaces + role checks
                 ├─ processes + optimistic concurrency
                 ├─ executable runs + append-only activity log
                 └─ pgx → PostgreSQL 17
```

Next.js обслуживает интерфейс и проксирует запросы. Вся серверная логика в Go-сервисе. SQL-миграции встроены в Go-бинарник и применяются при старте.

Основные каталоги:

```text
backend/cmd/server/          точка входа Go API
backend/internal/            config, database, auth, HTTP и process service
backend/migrations/          встроенные raw SQL-миграции
src/components/editor/       полотно и autosave
src/components/account/      auth, процессы, конфликты, перенос и версии
src/components/operations/   рабочие запуски, сроки и журнал
src/components/experience/   обучение, импорт/экспорт, шаблоны и симуляция
src/i18n/                    типизированные RU/EN-словари
src/lib/                     persistence, API client, validation и file format
tests/e2e/                   Playwright-сценарии
```

## Локальный запуск

Всё в контейнерах, нужен только Docker:

```sh
git clone https://github.com/Komron-Nazarov/ProcessCanvas.git
cd ProcessCanvas
docker compose up --build
```

Приложение откроется на [localhost:3000](http://localhost:3000).

Для разработки нужны Node.js 22+, pnpm, Go 1.24+ и Docker. Сначала база и API:

```sh
docker compose up -d postgres
cd backend
export DATABASE_URL="postgres://processcanvas:processcanvas@localhost:5433/processcanvas?sslmode=disable"
export FRONTEND_URL="http://localhost:3000"
go run ./cmd/server
```

Во втором терминале, из корня репозитория:

```sh
pnpm install
export GO_API_URL="http://localhost:8080"
pnpm dev
```

В PowerShell вместо `export NAME="value"` используйте `$env:NAME="value"`. Проверка API: [health](http://localhost:8080/health) и [ready](http://localhost:8080/ready). Гостевой редактор работает и без API.

## Конфигурация

Скопируйте `.env.example` в `.env.local` только при необходимости. `.env.example` содержит безопасные примеры, а не секреты. Для production обязательно замените пароль PostgreSQL, используйте HTTPS URL и `APP_ENV=production`; тогда session cookie получает флаг `Secure`.

Go поддерживает `DATABASE_URL`, `HTTP_PORT`, `FRONTEND_URL`, `APP_ENV`, `SESSION_COOKIE_NAME`, `SESSION_TTL_HOURS` и `AUTH_RATE_LIMIT_PER_MINUTE`. Next.js использует `GO_API_URL`. Compose также читает `POSTGRES_PASSWORD`.

## Сохранение, конфликты и версии

- Гостевой процесс сохраняется в браузере.
- Серверный процесс сохраняется с `expectedVersion`; более новая редакция возвращает `409` и никогда не перезаписывается автоматически.
- При недоступном API создаётся отдельный offline draft. После восстановления сети выполняется retry.
- При конфликте можно открыть серверную версию, сохранить локальные изменения отдельным процессом или оставить их локально.
- Autosave обновляет рабочее состояние. Неизменяемые снимки создаются только контрольной точкой или восстановлением.
- Восстановление создаёт новую текущую версию и сохраняет прежнюю историю.

## Рабочий режим

Симуляция остаётся безопасной проверкой локальной схемы. Раздел «Работа» решает другую задачу: создаёт реальный запуск сохранённого серверного процесса. Каждый запуск хранит снимок схемы и версии, поэтому дальнейшее редактирование шаблона не меняет уже начатую работу.

- Владелец и редактор могут запускать процесс, завершать шаги, выбирать ветку условия и отменять запуск.
- Наблюдатель видит состояние и журнал без права изменять их.
- Срок необязателен; просроченные активные запуски отдельно считаются в Operations-центре.
- Комментарий шага сохраняется вместе с автором и временем.
- Удаление процесса каскадно удаляет его запуски; для production перед таким действием нужен согласованный retention/архивный регламент.

## Тесты

```sh
pnpm lint
pnpm typecheck
pnpm test
pnpm build
```

Go, из папки `backend`:

```sh
go vet ./...
go test ./...
```

Для интеграционного теста API задайте `TEST_DATABASE_URL`: он создаёт временную схему в PostgreSQL и удаляет её после завершения.

Сценарии в браузере, при запущенных API и базе:

```sh
pnpm exec playwright install chromium
pnpm test:e2e
```

GitHub Actions запускает эти проверки на каждый push в `master` и собирает оба контейнера.

## Безопасность

- bcrypt для паролей; в PostgreSQL хранится только SHA-256-хеш случайного session token;
- `HttpOnly`, `SameSite=Lax`, а в production также `Secure` cookie;
- проверки ролей `owner`, `editor`, `viewer` для каждого процесса;
- CORS только для настроенного frontend origin и отдельная Origin-проверка всех браузерных изменяющих запросов;
- лимит размера JSON, строгий decoder, нейтральные API-ошибки и rate limiting регистрации/входа;
- request ID, структурированные логи, recovery, защитные HTTP-заголовки и server timeouts;
- почасовая очистка просроченных сессий, graceful shutdown, отдельные health/readiness;
- multi-stage образы и запуск контейнеров от непривилегированных пользователей.

## Ограничения

- нет приглашений участников и управления ролями в интерфейсе;
- ответственный шага вводится текстом, а не выбирается из участников;
- нет уведомлений о сроках и повторяющихся запусков;
- нет совместного редактирования в реальном времени;
- нет подтверждения email и восстановления пароля;
- без сети хранится один черновик текущего процесса.

Список проверок перед релизом: [docs/RELEASE_CHECKLIST.md](docs/RELEASE_CHECKLIST.md).

## English summary

ProcessCanvas is a visual workflow editor and runner. You draw a process, start it, complete steps, choose branches, set owners and deadlines, and read the activity log. Guests can edit in the browser without an account; signed-in users get server storage, version history and conflict handling. The frontend is Next.js, TypeScript and React Flow, the API is Go with PostgreSQL. In development, version 0.1.0.
