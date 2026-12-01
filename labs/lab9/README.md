# Лабораторная работа №9 — вариант 6

Go-сервис проверки палиндрома. GET /check?word=level возвращает JSON {"palindrome":true}. GET /healthz используется для HEALTHCHECK.

Из корня репозитория:

    go test ./labs/lab9/...
    docker build -f labs/lab9/Dockerfile.naive -t palindrome:naive labs/lab9
    docker build -f labs/lab9/Dockerfile -t palindrome:1.0.0 labs/lab9
    docker build -f labs/lab9/Dockerfile --target runtime-static -t palindrome:static labs/lab9
    docker images palindrome

Основной вариант — distroless/base-debian12:nonroot. Дополнительная стадия runtime-static предназначена для сравнения. Бинарник собран с CGO_ENABLED=0 и может работать в обоих runtime-образах. Запишите фактические размеры в lab9.md.

Запуск:

    docker run -d --name palindrome -p 8080:8080 palindrome:1.0.0
    curl.exe "http://localhost:8080/check?word=level"
    curl.exe http://localhost:8080/healthz
    docker inspect --format='{{.State.Health.Status}}' palindrome

Для публикации используйте команды из lab9.md, заменив <dockerhub_username> на собственный логин. Публикация требует авторизации владельца Docker Hub.
