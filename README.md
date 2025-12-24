# HSE HELP FOR SHOPOGOLIKI — Асинхронное межсервисное взаимодействие (ДЗ-4)

## Реализованные требования

### Основной функционал

#### Payments Service
*   Создание счёта (POST /accounts). Создаёт счёт (не более 1 на юзера), используя ON CONFLICT DO NOTHING.
*   Пополнение счёта (POST /accounts/topup). Валидация amount > 0 и атомарное пополнение через транзакцию.
*   Просмотр баланса (GET /accounts/balance). Возвращает текущий баланс пользователя.

#### Orders Service
*   Создание заказа (POST /orders). Создаёт заказ и асинхронно инициирует оплату через Outbox.
*   Просмотр заказов (GET /orders). Возвращает список заказов пользователя.
*   Статус заказа (GET /orders/{id}). Возвращает текущий статус (NEW, FINISHED, CANCELLED).

### Архитектура и технологии

*   Микросервисы. Чёткое разделение на Orders (:8081), Payments (:8083) и Gateway (:9095).
*   Transactional Outbox. В orders (таблица order_outbox) и payments (таблица payment_outbox).
*   Transactional Inbox. В payments (таблица payment_inbox с дедупликацией по message_id).
*   Idempotency. Гарантия effectively exactly once при списании денег (проверка существования платежа по orderid).
*   Concurrency. Атомарный UPDATE ... WHERE balance >= amount предотвращает гонки и уход в минус.
*   RabbitMQ. Транспорт для асинхронного взаимодействия (at-least-once доставка).

### Дополнительно

*   WebSocket.
*   Orders: Уведомления о смене статуса (ws://.../ws).
*   Payments: Уведомления о проводке платежа (ws://.../ws/payments).
*   Swagger. Документация API доступна, есть авто-генерация через swag init.
*   Docker. Полная контейнеризация всех сервисов и БД (docker compose up).

---

## Адреса и Инфраструктура

После запуска (docker compose up) сервисы доступны по следующим адресам:

### API Gateway
Единая точка входа для HTTP запросов.
*   Base URL: http://localhost:9095
*   Маршруты: /orders, /payments, /accounts

### Swagger Documentation
Интерактивная документация к API микросервисов.
*   Orders API: http://localhost:8081/swagger/index.html
*   Payments & Accounts API: http://localhost:8083/swagger/index.html

### WebSockets (через Gateway)
Для быстрой проверки можно использовать CLI утилиту websocat.

Статусы заказов:
```bash
websocat ws://localhost:9095/ws
```

### RabbitMQ Management
Веб-интерфейс для управления очередями и просмотра сообщений.
*   URL: http://localhost:15672
*   Логин/Пароль: user / pass

### PostgreSQL
*   Порт: 5434
*   DSN: postgres://user:pass@localhost:5434/payments?sslmode=disable

---

## Запуск проекта

### 1. Запуск всех сервисов (Docker Compose)
```bash
docker compose up -d --build
```

### 2. Запуск тестов (Scripts)
Скрипты лежат в папке scripts/.

Swagger smoke check:
```bash
cd scripts && ./swagger_check.sh
```

E2E тест (полный цикл заказа). Требует имя контейнера Postgres, узнать можно через docker ps:
```bash
cd scripts
DB_CONTAINER="hse-help-for-shopogoliki-postgres-1" TOPUP=1000 ./e2e.sh
```

WebSocket тест:
```bash
cd scripts && ./ws_check.sh
```

### 3. Локальный запуск (Go run)
Если Postgres и RabbitMQ уже запущены отдельно:
```bash
cd scripts && ./run_all.sh
```
