# Лабораторная работа №9. Работа с образами в Docker

**Вариант:** 6 — проверка палиндрома, Distroless  
**Приложение:** labs/lab9  
**API:** GET /check?word=level

## Цель

Изучить Dockerfile, контекст сборки, .dockerignore, multi-stage build, теги образов, публикацию в registry и HEALTHCHECK. Индивидуальное задание — реализовать сервис проверки палиндрома и использовать distroless/base, сравнив его с distroless/static.

## 1. Приложение

Реализован HTTP-сервис на Go. GET /check?word=level возвращает JSON с полем palindrome. Сравнение не зависит от регистра; буквы и цифры учитываются, пробелы и знаки пунктуации игнорируются. Пустое значение word отклоняется с HTTP 400. GET /healthz используется для проверки состояния контейнера.

Проверка:

    go test ./labs/lab9/...

## 2. Задание 1 — наивная сборка

Dockerfile.naive использует полный образ Go, копирует исходник и компилирует приложение в том же образе.

    docker build -f labs/lab9/Dockerfile.naive -t palindrome:naive labs/lab9
    docker images palindrome
    docker run -d --name palindrome-naive -p 8082:8080 palindrome:naive
    curl.exe "http://localhost:8082/check?word=level"
    docker rm -f palindrome-naive

Фактический размер naive: **[вписать результат docker images]**.

## 3. Задание 2 — .dockerignore

Файл labs/lab9/.dockerignore исключает Git-метаданные, Markdown, временные файлы, логи, Dockerfile и тесты из контекста сборки. Это уменьшает передаваемый Docker daemon контекст и снижает вероятность случайно включить лишние файлы. Сравните строки transferring context в выводе сборки до и после добавления файла.

    docker build --no-cache -f labs/lab9/Dockerfile.naive -t palindrome:naive labs/lab9

Фактический размер контекста до/после: **[вписать по выводу сборки]**.

## 4. Задание 3 — multi-stage build и Distroless

Основной Dockerfile использует отдельную стадию builder на golang:1.26-alpine, компилирует бинарник с CGO_ENABLED=0 и переносит только бинарный файл в финальный образ gcr.io/distroless/base-debian12:nonroot. В финальном образе отсутствуют компилятор, исходники и shell.

Вариант 6 требует именно distroless/base. Дополнительно объявлена стадия runtime-static для сравнения distroless/static. Так как бинарник собран статически, он может работать и в static. Base содержит базовые runtime-библиотеки, static предназначен для полностью статически слинкованных приложений и содержит меньше компонентов.

    docker build -f labs/lab9/Dockerfile -t palindrome:1.0.0 labs/lab9
    docker build -f labs/lab9/Dockerfile --target runtime-static -t palindrome:static labs/lab9
    docker images palindrome

| Образ | Размер |
|---|---:|
| Наивный palindrome:naive | [измерить] |
| Distroless/base palindrome:1.0.0 | [измерить] |
| Distroless/static palindrome:static | [измерить] |

Сокращение достигается за счёт multi-stage build: в runtime переносится только исполняемый файл, а не Go toolchain и исходный код. Distroless уменьшает поверхность атаки, поскольку в нём нет интерактивной оболочки и пакетного менеджера.

## 5. Задание 4 — тегирование

    docker tag palindrome:1.0.0 palindrome:1.0
    docker tag palindrome:1.0.0 palindrome:1
    docker tag palindrome:1.0.0 palindrome:latest
    docker tag palindrome:1.0.0 palindrome:stable
    docker images --digests palindrome

Теги 1.0.0, 1.0, 1, latest и stable обозначают конкретный релиз, совместимую линейку и каналы обновления. docker tag не копирует слои — несколько тегов ссылаются на один image ID. latest не рекомендуется как production-идентификатор, потому что после очередной публикации он может указывать на другой образ; для воспроизводимого развёртывания лучше использовать версионный тег или digest.

## 6. Задание 5 — Docker Hub

Публикация выполняется под личным аккаунтом Docker Hub:

    docker login
    docker tag palindrome:1.0.0 <dockerhub_username>/palindrome:1.0.0
    docker tag palindrome:1.0.0 <dockerhub_username>/palindrome:latest
    docker push <dockerhub_username>/palindrome:1.0.0
    docker push <dockerhub_username>/palindrome:latest

Страница образа: https://hub.docker.com/r/<dockerhub_username>/palindrome

Проверка скачивания:

    docker rmi <dockerhub_username>/palindrome:1.0.0
    docker pull <dockerhub_username>/palindrome:1.0.0
    docker run -d --name palindrome-pulled -p 8080:8080 <dockerhub_username>/palindrome:1.0.0
    curl.exe "http://localhost:8080/check?word=level"
    docker rm -f palindrome-pulled

Публикация требует авторизации владельца Docker Hub. После выполнения впишите фактический логин и ссылку на опубликованный образ.

## 7. Задание 6 — HEALTHCHECK

В Dockerfile задана проверка /healthz с интервалом 10 секунд, timeout 3 секунды, start period 5 секунд и тремя неудачными попытками. Так как Distroless не содержит shell, curl или wget, проверка запускает тот же бинарный файл с параметром -healthcheck; он делает HTTP-запрос к локальному health endpoint и завершается с кодом 0 только при HTTP 200.

    docker run -d --name palindrome -p 8080:8080 palindrome:1.0.0
    docker ps
    docker inspect --format='{{.State.Health.Status}}' palindrome
    docker inspect palindrome --format='{{json .State.Health}}'

Для проверки unhealthy временно измените обработчик /healthz, чтобы он возвращал HTTP 500, пересоберите образ, удалите старый контейнер и запустите новый. После нескольких интервалов статус должен стать unhealthy. Затем верните обработчик в рабочее состояние и пересоберите образ.

HEALTHCHECK позволяет обнаружить ситуацию, когда процесс контейнера существует, но приложение не обслуживает запросы. Оркестраторы и средства мониторинга могут использовать это состояние для диагностики и восстановления.

## Вывод

Создан Go-сервис проверки палиндрома, подготовлены наивный и multi-stage варианты Dockerfile, реализован Distroless runtime с HEALTHCHECK и отдельная стадия для сравнения distroless/base и distroless/static. Фактические размеры образов, контекста и результат публикации следует внести после выполнения команд на машине и в Docker Hub.
