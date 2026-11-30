# DevOps: лабораторные работы 6–10

В репозитории находится Employee Service на Go с HTTP/gRPC API, PostgreSQL, Docker и CI.

## Лабораторные работы

- [Лабораторная работа №6](lab6.md)
- [Лабораторная работа №9 — вариант 6: проверка палиндрома, Distroless](lab9.md)
- [Лабораторная работа №10 — вариант 6: Nginx Rate Limiting](lab10.md)

## Запуск основного приложения

Скопируйте .env.example в .env, затем выполните:

    docker compose up --build -d
    docker compose ps
    curl.exe http://localhost:8080/healthz

HTTP API доступен через Nginx на порту 8080. PostgreSQL доступен приложению во внутренней сети Compose. gRPC опубликован на порту 9090. Локальный файл .env исключён из Git.

Подробные команды проверки, описание архитектуры и индивидуальных заданий находятся в отчётах lab9.md и lab10.md.
