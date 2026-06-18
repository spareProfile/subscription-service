Задача: спроектировать и реализовать REST-сервис для агрегации данных об онлайн
подписках пользователей.

### Примечания к реализации
1. Стоимость подписки считается как price × число месяцев активности подписки внутри периода, концы включительно
2. Ограничения по стоимости нет по тз, поэтому стоимость пописки может быть 0.
3. Update обновляет все поля подписки, как и предполагает метод Put, но по-хорошему перенос подписки на другого пользователя должен определяться отдельной ручкой; метод Patch не добавлен, тк он не требуется по тз
4. Покрытие тестами не полное, тесты по тз не требуются, покрыта часть функционала, остальные тесты пишутся по аналогии; покрывать полностью слишком долго, а генерировать тесты и потом их проверять не имеет смысла для этой задачи
5. e2e тестов на всё приложение нет, они не требуются, но для прода их следует добавить
6. sslmode=disable для бд, поэтому без tls-сертификатов в сборке

### Запуск
1. Можно использовать Makefile для запуска/остановки приложения, запуска тестов, перегенерации swagger
```bash
# скопировать и заполнить env
cp .env.example .env
# поднять сервис
make up
# остановить
make down
# юнит
make test
# интеграционные на бд (нужен docker)
make test-integration
```
2. Запустить из docker compose
```bash
# скопировать и заполнить env
cp .env.example .env
# запустить
docker compose up --build -d
```

### Swagger 
http://localhost:8080/swagger/

### Эндпоинты

Базовый URL: `http://localhost:8080`

| Метод  | Путь                            | Описание                                |
|--------|---------------------------------|-----------------------------------------|
| POST   | `/subscriptions`                | Создать подписку                        |
| GET    | `/subscriptions/{id}`           | Получить подписку по ID                 |
| PUT    | `/subscriptions/{id}`           | Обновить подписку (полная замена полей) |
| DELETE | `/subscriptions/{id}`           | Удалить подписку                        |
| GET    | `/subscriptions`                | Список подписок (фильтры + пагинация)   |
| GET    | `/subscriptions/calculate-cost` | Суммарная стоимость за период           |
| GET    | `/healthz`                      | Проверка работоспособности (ping БД)    |
| GET    | `/swagger/`                     | Swagger UI                              |

Query-параметры:
- `GET /subscriptions` — `user_id` (UUID), `service_name`, `page` (по умолчанию 1), `page_size` (1–100, по умолчанию 20); все опциональны.
- `GET /subscriptions/calculate-cost` — `from`, `to` (формат `MM-YYYY`, обязательны); `user_id`, `service_name` (опционально).

Все даты в запросах и ответах — в формате `MM-YYYY`.

### Примеры запросов (curl)

Создать подписку:
```bash
curl -i -X POST http://localhost:8080/subscriptions \
  -H 'Content-Type: application/json' \
  -d '{
        "service_name": "Yandex Plus",
        "price": 400,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "start_date": "07-2025",
        "end_date": "12-2025"
      }'
# 201 Created, заголовок Location: /subscriptions/<id>
# {
#   "id": "8f2b...","service_name":"Yandex Plus","price":400,
#   "user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba",
#   "start_date":"07-2025","end_date":"12-2025","created_at":"2026-06-18T12:00:00Z"
# }
```

Получить подписку по ID:
```bash
curl http://localhost:8080/subscriptions/8f2b0b3e-1c4a-4f6e-9d2a-0a1b2c3d4e5f
```

Обновить подписку (полная замена полей):
```bash
curl -X PUT http://localhost:8080/subscriptions/8f2b0b3e-1c4a-4f6e-9d2a-0a1b2c3d4e5f \
  -H 'Content-Type: application/json' \
  -d '{
        "service_name": "Yandex Plus",
        "price": 500,
        "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
        "start_date": "07-2025"
      }'
```

Удалить подписку:
```bash
curl -i -X DELETE http://localhost:8080/subscriptions/8f2b0b3e-1c4a-4f6e-9d2a-0a1b2c3d4e5f
# 204 No Content
```

Список с фильтрами и пагинацией:
```bash
curl 'http://localhost:8080/subscriptions?user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus&page=1&page_size=20'
# {"subscriptions":[...],"total_count":1,"total_pages":1,"page":1,"page_size":20}
```

Суммарная стоимость за период (`from`/`to` обязательны, фильтры опциональны):
```bash
curl 'http://localhost:8080/subscriptions/calculate-cost?from=07-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba'
# {"cost":2400,"user_id":"60601fee-2bf1-4721-ae6f-7636e79a0cba","from":"07-2025","to":"12-2025"}
```

Проверка работоспособности:
```bash
curl http://localhost:8080/healthz
# {"status":"ok"}
```
