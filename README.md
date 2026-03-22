# Room Booking Service

Сервис бронирования переговорок (тестовое задание).

API реализовано по спецификации [api.yaml](./api.yaml) для обязательной части ТЗ:
- `/dummyLogin` c JWT (`user_id`, `role`) и фиксированными UUID для `admin/user`
- CRUD-сценарии по переговоркам, расписанию, слотам и бронированиям
- `/_info` для healthcheck
- `/swagger/index.html` для Swagger UI

Дополнительно реализован бонусный endpoint:
- `POST /register` — регистрация пользователя с сохранением в БД и хешированием пароля
- `POST /login` — авторизация по email/паролю с выдачей JWT

## Стек

- Go 1.24
- Chi router
- PostgreSQL 16
- Docker Compose
- Unit + integration tests

## Быстрый старт

### Вариант 1: через Docker Compose (рекомендуется)

```bash
make up
make seed
make smoke
```

Сервис будет доступен на `http://localhost:8080`.

Остановить:

```bash
make down
```

### Вариант 2: локальный запуск без Docker

1. Поднять PostgreSQL (локально или в контейнере).
2. Установить env-переменные (см. раздел ниже).
3. Запустить:

```bash
go run ./cmd/server
```

При старте сервис автоматически подключается к БД и применяет SQL-миграции из `migrations/` через `goose`.

## Переменные окружения

| Переменная | По умолчанию | Описание |
|---|---|---|
| `PORT` | `8080` | HTTP-порт сервиса |
| `JWT_SECRET` | `dev-jwt-secret` | Секрет подписи JWT |
| `DB_HOST` | `postgres` | Хост PostgreSQL |
| `DB_PORT` | `5432` | Порт PostgreSQL |
| `DB_NAME` | `room_booking` | Имя БД |
| `DB_USER` | `room_booking` | Пользователь БД |
| `DB_PASSWORD` | `room_booking` | Пароль БД |
| `DB_SSLMODE` | `disable` | SSL mode для PostgreSQL |

## Основные команды

```bash
make help      # список команд
make up        # build + запуск docker compose
make down      # остановка и удаление томов
make logs      # логи docker compose
make ps        # статус контейнеров
make smoke     # GET /_info -> 200
make seed      # заполнить БД тестовыми данными
make test      # go test ./...
make testInfo  # go test ./... -v
make test-integration # DB integration tests (run in Go container against postgres container)
make swagger   # сгенерировать Swagger из аннотаций
make cover     # coverage summary
make lint      # go vet ./...
make fmt       # gofmt
make tidy      # go mod tidy
```

## Архитектура и структура проекта

```text
cmd/server/main.go                    # композиция зависимостей, роутер, middleware, startup
internal/auth                         # JWT manager, fixed users for dummy login
internal/config                       # конфиг из env и сборка DSN
internal/room                         # доменная логика переговорок
internal/schedule                     # доменная логика расписаний
internal/slot                         # генерация и выдача слотов
internal/booking                      # доменная логика бронирований
internal/storage/postgres             # postgres repositories + запуск goose-миграций в рантайме
internal/transport/http/handler       # HTTP handlers
internal/transport/http/middleware    # auth, role-check, request logging, recoverer
internal/transport/http/dto           # HTTP DTO + валидации
internal/transport/http/apierror      # единый формат API ошибок
migrations/001_init.sql               # схема БД и индексы
docker/app.Dockerfile                 # контейнер приложения
docker/seed.sql                       # SQL-набор тестовых данных для make seed
docker-compose.yaml                   # app + postgres + healthcheck
```

## Реализованные endpoint’ы (обязательная часть)

- `GET /_info` — health endpoint, всегда `200`
- `POST /dummyLogin` — выдача JWT по роли `admin|user`
- `GET /rooms/list` — список переговорок (`admin`,`user`)
- `POST /rooms/create` — создание переговорки (`admin`)
- `POST /rooms/{roomId}/schedule/create` — одноразовое расписание (`admin`)
- `GET /rooms/{roomId}/slots/list?date=YYYY-MM-DD` — свободные слоты (`admin`,`user`)
- `POST /bookings/create` — создать бронь (`user`)
- `GET /bookings/list?page=&pageSize=` — список всех броней (`admin`)
- `GET /bookings/my` — будущие брони текущего пользователя (`user`)
- `POST /bookings/{bookingId}/cancel` — отмена брони (идемпотентно, только владелец) (`user`)

## Реализованные endpoint’ы (бонусная часть)

- `POST /register` — регистрация пользователя в БД (email/password/role)
- `POST /login` — авторизация по email/паролю с выдачей JWT

## Уточнения по контракту `api.yaml`

- `POST /login`: дополнительно возвращается `400 INVALID_REQUEST` для невалидного тела запроса (битый JSON, невалидный email, пустой пароль). Это расширение валидации входных данных, совместимое с общей моделью ошибок API.
- `POST /bookings/{bookingId}/cancel`: дополнительно возвращается `400 INVALID_REQUEST`, если `bookingId` в path не является корректным UUID.

## Стратегия генерации слотов

Принята стратегия ленивой генерации при чтении:

1. На `GET /rooms/{roomId}/slots/list?date=...` сервис берёт расписание переговорки.
2. Если расписания нет, возвращает пустой список.
3. Если дата попадает в `daysOfWeek`, сервис рассчитывает 30-минутные интервалы в UTC для этого дня.
4. Каждый слот upsert’ится в БД по уникальному ключу `(room_id, start_at, end_at)`.
5. Возвращаются только свободные слоты (без активной брони).

Плюсы подхода:
- не нужно заранее материализовывать слоты на большой горизонт;
- стабильные `slotId` гарантируются хранением в БД;
- в приоритетном сценарии запроса ближайших дат работает предсказуемо и быстро.

## Бизнес-правила, которые реализованы

- Время хранится и отдаётся в UTC.
- Только `admin` может создавать переговорки и расписания.
- Только `user` может создавать/отменять свои брони.
- Бронь в прошлом запрещена (`400 INVALID_REQUEST`).
- Один слот может иметь только одну активную бронь (`409 SLOT_ALREADY_BOOKED`), защита на уровне БД (partial unique index).
- Для комнаты без расписания слоты не создаются и возвращается пустой список.
- `/bookings/my` возвращает только будущие брони пользователя.
- Повторная отмена уже отменённой брони возвращает `200` и актуальное состояние (идемпотентность).

## Тестирование

Запуск всех тестов:

```bash
go test ./...
```

Запуск интеграционных тестов на PostgreSQL:

```bash
make test-integration
```

Покрытие:

```bash
make cover
```

В проекте есть:
- unit-тесты бизнес-логики и HTTP-слоя;
- интеграционные сценарии на реальной PostgreSQL:
  - создание переговорки -> расписание -> получение слотов -> бронирование;
  - отмена брони и проверка идемпотентности.
  - комната без расписания -> пустой список слотов;
  - запрет бронирования для роли admin;
  - запрет бронирования слота в прошлом;
  - `/bookings/my` возвращает только будущие брони;
  - `/_info` всегда возвращает 200.

## Swagger

Генерация документации:

```bash
make swagger
```

После запуска сервиса Swagger UI доступен по адресу:

```text
http://localhost:8080/swagger/index.html
```

## Пример минимального сценария через API

Получить токены:

```bash
curl -s -X POST http://localhost:8080/dummyLogin \
  -H 'Content-Type: application/json' \
  -d '{"role":"admin"}'

curl -s -X POST http://localhost:8080/dummyLogin \
  -H 'Content-Type: application/json' \
  -d '{"role":"user"}'
```

Далее:
1. `admin` создаёт комнату.
2. `admin` создаёт расписание комнате.
3. `user` запрашивает доступные слоты на дату.
4. `user` создаёт бронь по `slotId`.
5. `user` отменяет бронь.

## Примечание по Git workflow

Разработка велась в ветке `main` без отдельного feature-branch потока.
Причина: задание выполнялось мной одним в интенсивном режиме, поэтому разделение на дополнительные ветки не давало практической пользы для текущего процесса.
