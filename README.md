# deliveryFraudEngine

Учебный антифрод-сервис для заказов доставки на Go. Принимает заказ по HTTP,
параллельно проверяет его тремя правилами по истории прошлых заказов в
PostgreSQL и возвращает вердикт: `ALLOW`, `REVIEW` или `REJECT`.

## Как это работает

Каждое правило начисляет баллы риска:

| Правило | Что проверяет | Баллы |
|---|---|---|
| `card_cluster` | одна карта у нескольких телефонов | 1 чужой — 25, 2 — 50, 3 и больше — 80 |
| `device_cluster` | одно устройство у нескольких телефонов | 1 чужой — 30, 2 — 60, 3 и больше — 90 |
| `address_density` | много заказов на один дом за последний час | 3+ — 20, 5+ — 50, 8+ — 70 |

Правила выполняются параллельно в отдельных горутинах с общим таймаутом 30 мс.
Сумма баллов определяет вердикт: от 70 — `REJECT`, от 30 — `REVIEW`, ниже —
`ALLOW`. Если правило упало с ошибкой или не уложилось в таймаут, вердикт
не может быть `ALLOW`: неполная проверка поднимается минимум до `REVIEW`.

`user_id` должен быть номером телефона: после нормализации (8... и
10-значные номера приводятся к виду 7...) проверяется, что это 11 цифр,
начиная с 7, иначе сервис вернёт `400`.

Заказ и результат оценки сохраняются в PostgreSQL (таблицы `orders` и
`evaluations`), поэтому следующие заказы проверяются уже с учётом истории.

## Структура проекта

- `domain` — модели заказа, вердикта и интерфейс правила
- `service` — движок параллельной оценки, `service/rules` — сами правила
- `repository` — интерфейс хранилища, `repository/postgres` — реализация на pgx
- `transport/http` — HTTP handler, роутер и middleware
- `hasher` — нормализация телефона и хэшей
- `config` — конфигурация из переменных окружения
- `migrations` — SQL-миграции
- `server` — точка входа, сборка всех компонентов

## Запуск

Нужны Go и Docker.

1. Поднять PostgreSQL и pgAdmin:

   ```powershell
   docker compose up -d
   ```

2. Применить миграцию:

   ```powershell
   Get-Content migrations/000001_init.up.sql | docker compose exec -T postgres psql -U postgres -d antifraud
   ```

3. Создать файл `.env` в корне проекта:

   ```env
   APP_ENV=local
   HTTP_PORT=8080
   POSTGRES_DSN=postgres://postgres:postgres@localhost:5433/antifraud?sslmode=disable
   ```

4. Запустить сервис:

   ```powershell
   go run ./server
   ```

pgAdmin доступен на http://localhost:8081 (логин `admin@admin.com`, пароль
`admin`), сервер внутри него: хост `postgres`, порт `5432`, база `antifraud`.

## Примеры запросов (Postman)

Проверка, что сервис жив: метод **GET**, адрес `http://localhost:8080/health`,
ответ `{"status":"ok"}`.

Оценка заказа: метод **POST**, адрес `http://localhost:8080/evaluate`,
вкладка **Body → raw → JSON**:

```json
{
  "order_id": "demo-1",
  "user_id": "+79001111111",
  "card_hash": "card-aaa",
  "device_fingerprint": "dev-1",
  "building_hash": "bld-1"
}
```

Ответ: `{"verdict":"ALLOW","risk_score":0,"rule_results":{}}`

Если отправить ещё три заказа с той же картой `card-aaa`, но с других
телефонов, устройств и домов (`demo-2` / `+79002222222` / `dev-2` / `bld-2`
и так далее), риск будет расти: второй телефон даст 25 баллов (`ALLOW`),
третий — 50 (`REVIEW`), четвёртый — 80 (`REJECT`).

Заказ с `user_id`, который не является номером телефона, получит `400`:
`{"error":"invalid user_id: expected phone number"}`.

Перед повторной демонстрацией историю можно очистить:

```powershell
docker compose exec postgres psql -U postgres -d antifraud -c "TRUNCATE orders, evaluations;"
```