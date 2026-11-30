# Лабораторная работа №10. Docker Compose

**Вариант:** 6 — Rate Limiting через Nginx  
**Приложение:** Employee Service (GET /employees/{id}, GET /healthz)

## Цель

Описать многоконтейнерное приложение через Docker Compose, настроить зависимости и healthcheck, переменные окружения, PostgreSQL с постоянным томом и Nginx с ограничением частоты запросов от одного IP-адреса.

## 1. Архитектура

Compose-стек включает три сервиса:

- db — PostgreSQL 16, named volume employee-db-data, healthcheck pg_isready;
- api — Employee Service, подключается к БД по DNS-имени db, HTTP доступен только внутри сети;
- proxy — Nginx, публикует HTTP-порт хоста и проксирует запросы к api:8080.

Для лабораторной №10 выбран Employee Service из текущего репозитория. Это допустимо: методичка для варианта 6 разрешает любой сервис с GET-эндпоинтом. Здесь не требуется приложение-палиндром из лабораторной №9.

## 2. Задание 1 — Compose-стек

Файл compose.yaml описывает PostgreSQL, приложение и Nginx в общей bridge-сети appnet. Для PostgreSQL настроен healthcheck. Приложение запускается только после состояния service_healthy базы. Nginx запускается после прохождения healthcheck приложения.

    Copy-Item .env.example .env
    # При необходимости измените DB_PASSWORD в .env
    docker compose config
    docker compose up --build -d
    docker compose ps

Проверка HTTP API через Nginx:

    curl.exe http://localhost:8080/healthz
    curl.exe -i -X POST http://localhost:8080/employees -H "Content-Type: application/json" -d '{"full_name":"Ivan Ivanov","position":"Engineer","salary":80000}'
    curl.exe http://localhost:8080/employees/1
    curl.exe -i -X PATCH http://localhost:8080/employees/1/position -H "Content-Type: application/json" -d '{"position":"Senior Engineer"}'

Используйте ID, реально полученный из ответа POST, вместо 1, если он отличается. Проверка таблицы:

    docker compose exec db psql -U employee_user -d employees -c "SELECT id, full_name, position, salary, hired_on FROM employees;"

## 3. Задание 2 — переменные окружения

.env.example содержит шаблон DB_PASSWORD и APP_PORT. Локальный .env исключён через .gitignore и не должен попадать в Git.

Измените APP_PORT=8081 в .env и примените:

    docker compose up -d
    curl.exe http://localhost:8081/healthz

Приложение и Docker-образ не меняются — меняется только опубликованный порт Nginx.

## 4. Задание 3 — персистентность PostgreSQL

Создайте сотрудника через POST и запомните его ID. Затем проверьте сохранение данных:

    docker compose down
    docker compose up -d
    curl.exe http://localhost:8080/employees/<ID>

Запись должна сохраниться, поскольку docker compose down удаляет контейнеры и сеть, но оставляет named volume. Для демонстрации удаления данных:

    docker compose down -v
    docker compose up --build -d
    curl.exe -i http://localhost:8080/employees/<ID>

После down -v PostgreSQL инициализируется заново, и ранее созданный сотрудник отсутствует. Команду с -v используйте только для демонстрации: она удаляет данные тома.

## 5. Задание 4 — логи и отладка

    docker compose logs -f api
    docker compose exec api sh
    docker compose config
    docker compose ps

Внутри контейнера API используется Alpine, поэтому доступна оболочка sh. Команда config показывает итоговую конфигурацию после подстановки переменных окружения.

## 6. Задание 5 — остановка и очистка

    docker compose stop
    docker compose ps
    docker compose start
    docker compose down
    docker volume ls
    docker compose down -v
    docker volume ls

| Команда | Контейнеры | Сеть | Named volume |
|---|---|---|---|
| stop | Останавливает, но сохраняет | Сохраняется | Сохраняется |
| down | Удаляет | Удаляет | Сохраняется |
| down -v | Удаляет | Удаляет | Удаляет |

## 7. Задание 6 — обработка ошибок и healthcheck

PostgreSQL healthcheck использует pg_isready. Условие depends_on: condition: service_healthy не позволяет запускать API до готовности БД. API также имеет собственный healthcheck по /healthz; Nginx ждёт service_healthy.

Для демонстрации зависимости временно удалите блок healthcheck у db или измените условие запуска API на обычный список depends_on. Сравните запуск и логи. После эксперимента обязательно восстановите healthcheck и условие service_healthy.

## 8. Индивидуальное задание — Nginx Rate Limiting

В nginx/default.conf объявлена зона учёта запросов:

    limit_req_zone $binary_remote_addr zone=per_ip:10m rate=5r/s;

Она учитывает IP-адрес клиента и допускает среднюю частоту 5 запросов в секунду. В серверном блоке применяется:

    limit_req zone=per_ip burst=2 nodelay;
    limit_req_status 429;

Допускается небольшой кратковременный burst из двух запросов; избыточные запросы получают HTTP 429 Too Many Requests. Nginx передаёт допустимые запросы на http://api:8080.

Проверка одиночного запроса:

    curl.exe -i http://localhost:8080/healthz

Быстрая серия запросов из PowerShell:

    1..20 | ForEach-Object {
      curl.exe -s -o NUL -w "%{http_code}" http://localhost:8080/healthz
    }

В выводе должны встречаться успешные ответы и HTTP 429 при превышении лимита. Для просмотра причин:

    docker compose logs -f proxy

HTTP-порт API не опубликован на хосте. Это сделано намеренно, чтобы нельзя было обойти rate limiting прямым обращением к приложению. HTTP-трафик с хоста проходит через Nginx. gRPC-порт приложения остаётся опубликованным отдельно.

## Вывод

Подготовлен Compose-стек PostgreSQL + Employee Service + Nginx. PostgreSQL хранит данные в named volume, готовность сервисов контролируется healthcheck и depends_on. Вариант 6 реализован через Nginx Rate Limiting: запросы учитываются по IP-адресу, превышение лимита возвращает HTTP 429. Фактические результаты команд и скриншоты следует добавить после запуска стека.
