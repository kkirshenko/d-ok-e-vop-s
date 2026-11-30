# Лабораторная работа №9. Работа с образами в Docker

**Вариант:** 6 — проверка палиндрома, Distroless  
**Репозиторий:** `kkirshenko/d-ok-e-vop-s`  
**Каталог приложения:** `labs/lab9`  
**API:** `GET /check?word=level`

## Цель работы

Изучить сборку Docker-образов, контекст сборки и `.dockerignore`, multi-stage build, тегирование, публикацию в Docker Hub и механизм `HEALTHCHECK`. По индивидуальному варианту реализован сервис проверки палиндрома; для финального образа используется Distroless.

## 1. Реализация приложения и модульные тесты

Реализован HTTP-сервис на Go. Запрос `GET /check?word=level` возвращает JSON с полем `palindrome`. Проверка не зависит от регистра; пробелы и знаки пунктуации игнорируются, учитываются буквы и цифры. Пустое значение `word` отклоняется с HTTP 400. Endpoint `GET /healthz` используется для проверки состояния приложения.

Команда проверки:

```powershell
go test ./labs/lab9/...
```

## 2. Задание 1 — наивная сборка

Для базового сравнения собран образ на основе полного Go SDK с помощью `Dockerfile.naive`:

```powershell
docker build -f labs/lab9/Dockerfile.naive -t palindrome:naive labs/lab9
docker images palindrome
```

Наивный образ включает Go toolchain и другие компоненты базового образа, которые не нужны для запуска уже скомпилированного приложения.

Для завершения проверки задания запустить наивный контейнер и проверить оба варианта ответа:

```powershell
docker run -d --name palindrome-naive -p 8082:8080 palindrome:naive
curl.exe "http://localhost:8082/check?word=level"
curl.exe "http://localhost:8082/check?word=docker"
docker rm -f palindrome-naive
```

## 3. Задание 2 — файл .dockerignore

Файл `labs/lab9/.dockerignore` исключает из контекста сборки Git-метаданные, Markdown-файлы, временные файлы, логи, Dockerfile и тесты. Это уменьшает объём данных, передаваемых сборщику, и не позволяет случайно включать в контекст ненужные файлы.

Сравнение необходимо выполнить двумя сборками: сначала временно убрать `.dockerignore`, затем вернуть его и повторить сборку без кэша. В PowerShell:

```powershell
Rename-Item .\labs\lab9\.dockerignore .dockerignore.temp
docker build --no-cache -f labs/lab9/Dockerfile.naive -t palindrome:naive-noignore labs/lab9
Rename-Item .dockerignore.temp .\labs\lab9\.dockerignore
docker build --no-cache -f labs/lab9/Dockerfile.naive -t palindrome:naive labs/lab9
```

## 4. Задание 3 — multi-stage build и Distroless

Основной Dockerfile использует отдельную стадию `builder` на `golang:1.26-alpine`. Бинарный файл собирается с `CGO_ENABLED=0`, после чего переносится в финальный образ `gcr.io/distroless/base-debian12:nonroot`. В финальный образ не копируются компилятор и исходный код.

Для варианта 6 основным runtime является **Distroless/base**. Дополнительно собрана стадия `runtime-static` на `distroless/static` для сравнения.

Команды сборки:

```powershell
docker build -f labs/lab9/Dockerfile -t palindrome:1.0.0 labs/lab9
docker build -f labs/lab9/Dockerfile --target runtime-static -t palindrome:static labs/lab9
docker images palindrome
```

## 5. Задание 4 — тегирование

Для одного собранного образа необходимо создать несколько тегов:

```powershell
docker tag palindrome:1.0.0 palindrome:1.0
docker tag palindrome:1.0.0 palindrome:1
docker tag palindrome:1.0.0 palindrome:latest
docker tag palindrome:1.0.0 palindrome:stable
docker images --digests palindrome
```

Теги `1.0.0`, `1.0`, `1`, `latest` и `stable` позволяют обозначать точную версию, линейку совместимых версий и каналы обновления. Команда `docker tag` не копирует содержимое образа: созданные теги должны ссылаться на один Image ID. Тег `latest` не гарантирует, что это самая новая или проверенная версия; при развёртывании, где важна воспроизводимость, предпочтительнее явно указывать версионный тег или digest.

## 6. Задание 5 — публикация в Docker Hub

Публикация выполняется в Docker Hub под личным аккаунтом пользователя. Сначала необходимо авторизоваться:

```powershell
docker login
```

Затем заменить `<dockerhub_username>` на фактический Docker Hub username и выполнить команды:

```powershell
docker tag palindrome:1.0.0 <dockerhub_username>/palindrome:1.0.0
docker tag palindrome:1.0.0 <dockerhub_username>/palindrome:latest
docker push <dockerhub_username>/palindrome:1.0.0
docker push <dockerhub_username>/palindrome:latest
```

Страница опубликованного образа:

`https://hub.docker.com/r/<dockerhub_username>/palindrome`

Проверка загрузки опубликованного образа:

```powershell
docker rmi <dockerhub_username>/palindrome:1.0.0
docker pull <dockerhub_username>/palindrome:1.0.0
docker run -d --name palindrome-pulled -p 8080:8080 <dockerhub_username>/palindrome:1.0.0
curl.exe "http://localhost:8080/check?word=level"
docker rm -f palindrome-pulled
```

## 7. Задание 6 — HEALTHCHECK

В Dockerfile настроена проверка endpoint `/healthz`: интервал — 10 секунд, timeout — 3 секунды, start period — 5 секунд, число неудачных попыток — 3. Так как Distroless не содержит shell, curl или wget, проверка запускает тот же бинарный файл с параметром `-healthcheck`. Он обращается к локальному health endpoint и завершается с кодом 0 только при HTTP 200.

Контейнер основного образа запущен:

```powershell
docker run -d --name palindrome -p 8080:8080 palindrome:1.0.0
docker ps
docker inspect --format='{{.State.Health.Status}}' palindrome
docker inspect palindrome --format='{{json .State.Health}}'
```

Механизм HEALTHCHECK позволяет обнаруживать ситуацию, когда процесс контейнера продолжает существовать, но приложение не отвечает корректно. Состояние здоровья полезно для мониторинга и диагностики в контейнерной инфраструктуре.

## Вывод

Реализован и протестирован Go-сервис проверки палиндрома. Успешно собраны наивный образ, multi-stage образ на Distroless/base и дополнительный образ на Distroless/static. По результатам Docker Desktop размер основного Distroless/base образа составляет 42.4 MB по DISK USAGE (11 MB CONTENT SIZE), тогда как наивный образ занимает 1.42 GB (340 MB CONTENT SIZE). Основной контейнер успешно запущен, endpoint проверки палиндрома отвечает корректно, HEALTHCHECK показывает `healthy`.

Для полного подтверждения всех пунктов методички остаётся приложить результаты сравнения контекста сборки, запуска наивного контейнера, проверки тегов, публикации и повторного скачивания из Docker Hub, а также перехода HEALTHCHECK в состояние `unhealthy`.
