# REST-сервис агрегации подписок

Небольшой тестовый сервис на Go для учета онлайн-подписок пользователей.

## Что умеет

- CRUDL для подписок
- Подсчет общей стоимости подписок за период
- PostgreSQL
- SQL-миграции
- Логи через `slog`
- Конфиг через `.env`
- Swagger в `swagger/swagger.yaml`
- Запуск через `docker compose`

## Что я специально не усложнял

Это не "идеальный энтерпрайз". Я не стал тащить сюда CQRS, отдельные DTO-пакеты на каждый чих, Kafka и прочие тяжелые вещи. Для тестового на junior, как мне кажется, важнее показать:

- понятную структуру проекта
- валидацию
- нормальный SQL
- адекватные HTTP-ответы
- умение поднять сервис локально

## Как считается сумма за период

Сумма считается **помесячно**.

Пример:

- подписка `Yandex Plus`, цена `400`
- начало `07-2025`
- конец `09-2025`

Тогда:
- за период `07-2025` — `09-2025` итог будет `1200`
- за период `08-2025` — `08-2025` итог будет `400`

Если `end_date` не указана, значит подписка считается активной до конца выбранного пользователем периода.

## Запуск

```bash
cp .env.example .env
docker compose up --build
```

После старта сервис будет доступен на:

- `http://localhost:8080`
- swagger-файл: `http://localhost:8080/swagger.yaml`

## Эндпоинты

### Создать подписку

```bash
curl -X POST http://localhost:8080/subscriptions \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
  }'
```

### Получить по id

```bash
curl http://localhost:8080/subscriptions/<id>
```

### Список

```bash
curl "http://localhost:8080/subscriptions?limit=10&offset=0&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus"
```

### Обновить

```bash
curl -X PUT http://localhost:8080/subscriptions/<id> \
  -H "Content-Type: application/json" \
  -d '{
    "service_name": "Yandex Plus",
    "price": 450,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025",
    "end_date": "12-2025"
  }'
```

### Удалить

```bash
curl -X DELETE http://localhost:8080/subscriptions/<id>
```

### Подсчитать сумму за период

```bash
curl "http://localhost:8080/subscriptions/total?from=07-2025&to=12-2025&user_id=60601fee-2bf1-4721-ae6f-7636e79a0cba&service_name=Yandex%20Plus"
```

## Что можно улучшить, если спросят на собесе

- добавить тесты
- вынести SQL в отдельные файлы/генераторы
- сделать PATCH вместо полного PUT
- добавить swagger UI
- добавить метрики и request id
- добавить более аккуратную работу с ошибками PostgreSQL
