# Лабораторная работа №11. Введение в Kubernetes: оркестрация контейнеров

**Вариант:** 6  
**Приложение:** сервис сотрудников (Employee Service), лабораторная работа №6.

## Цель работы

Изучить основные объекты Kubernetes (Pod, Deployment, Service), освоить работу с локальным кластером, научиться развёртывать приложение, масштабировать его и выполнять rolling update. Для индивидуального задания варианта 6 настроить NGINX Ingress Controller и доступ к Employee Service по хосту app.local.

## Используемое приложение и особенности реализации

В качестве приложения используется Employee Service из корня репозитория. Его HTTP API слушает порт 8080, gRPC — порт 9090. Endpoint проверки состояния, реализованный в исходном коде, — GET /healthz.

**Важное уточнение относительно примера в методичке:** в шаблоне Deployment на страницах 5–6 указан путь /health, однако в Employee Service такого маршрута нет. Реальный маршрут — /healthz, поэтому readinessProbe и livenessProbe настроены на /healthz. Это необходимо для корректного перехода Pod в Ready.

Контейнер запускается без DB_HOST и использует предусмотренный приложением MemoryRepository. PostgreSQL в рамках этой лабораторной не разворачивается. Поэтому данные сотрудников находятся в памяти каждого Pod и не являются общими или постоянными; для проверки балансировки и Ingress используется endpoint /healthz.

Образ palindrome из labs/lab9 не используется: он относится к отдельному сервису проверки палиндромов, а вариант 6 лабораторной №11 требует Employee Service.

## Подготовленные файлы

| Файл | Назначение |
|---|---|
| labs/lab11/kind-config.yaml | Конфигурация локального кластера kind с пробросом портов 80/443 |
| labs/lab11/deployment.yaml | Deployment с двумя репликами, probes и ресурсными ограничениями |
| labs/lab11/service.yaml | Service типа ClusterIP |
| labs/lab11/ingress.yaml | Ingress с классом nginx и хостом app.local |
| labs/lab11/README.md | Пошаговая инструкция для Windows PowerShell |

## Задание 1. Развёртывание в Kubernetes

Сборка образа из корневого Dockerfile:

```powershell
docker build -t employee-service:1.0.0 .
kind create cluster --name devops-lab --config labs/lab11/kind-config.yaml
kubectl cluster-info
kubectl get nodes
kind load docker-image employee-service:1.0.0 --name devops-lab
kubectl apply -f labs/lab11/deployment.yaml
kubectl rollout status deployment/employee-service
kubectl get deployments
kubectl get pods -l app=employee-service
```

Deployment задаёт две реплики. Readiness probe проверяет готовность HTTP endpoint /healthz; liveness probe проверяет жизнеспособность того же endpoint. Если проверка liveness систематически завершается ошибкой, kubelet перезапускает контейнер. Readiness управляет допуском Pod к трафику Service.

**Фактический результат выполнения:** заполнить после запуска команд. Ожидается 2/2 Ready и STATUS Running у двух Pod.

**Доказательства:** скриншот вывода kubectl get nodes, kubectl get deployments и kubectl get pods.

## Задание 2. Service и доступ к приложению

```powershell
kubectl apply -f labs/lab11/service.yaml
kubectl get services
kubectl get endpoints employee-service
kubectl port-forward svc/employee-service 8080:80
```

В другом терминале:

```powershell
curl.exe -i http://localhost:8080/healthz
```

Service типа ClusterIP предоставляет стабильную внутреннюю точку доступа и распределяет запросы между Pod, выбранными по метке app=employee-service. Port-forward временно перенаправляет локальный порт 8080 на порт 80 Service.

**Фактический результат выполнения:** заполнить HTTP-код и тело ответа после проверки. Ожидается HTTP 200 и {"status":"ok"}.

**Доказательства:** вывод kubectl get svc/endpoints и curl.exe.

## Задание 3. Масштабирование

```powershell
kubectl scale deployment employee-service --replicas=4
kubectl get pods -l app=employee-service
kubectl scale deployment employee-service --replicas=2
kubectl get pods -l app=employee-service
```

При увеличении replicas с 2 до 4 контроллер Deployment создаёт два дополнительных Pod. При уменьшении до 2 два лишних Pod завершаются. Service продолжает использовать селектор меток и автоматически направляет запросы на доступные Pod.

**Фактический результат выполнения:** записать число Pod после каждого изменения.

**Доказательства:** вывод kubectl get pods при четырёх и двух репликах.

## Задание 4. Rolling update и rollback

Создание второго тега и загрузка его в kind:

```powershell
docker tag employee-service:1.0.0 employee-service:1.1.0
kind load docker-image employee-service:1.1.0 --name devops-lab
kubectl set image deployment/employee-service app=employee-service:1.1.0
kubectl rollout status deployment/employee-service
kubectl rollout history deployment/employee-service
```

В рамках демонстрации тег 1.1.0 указывает на тот же собранный бинарный образ, что и 1.0.0. Меняется ссылка на образ в шаблоне Pod, что позволяет проверить механизм rollout без изменения логики приложения.

Откат:

```powershell
kubectl rollout undo deployment/employee-service
kubectl rollout status deployment/employee-service
kubectl get deployment employee-service -o jsonpath='{.spec.template.spec.containers[0].image}'
```

После отката ожидается employee-service:1.0.0.

Rolling update не приводит к плановому простою, потому что стратегия Deployment задана как maxUnavailable: 0 и maxSurge: 1: Kubernetes сначала создаёт дополнительный Pod и ожидает успешной readinessProbe, а затем удаляет старый Pod. Пока новый экземпляр не готов, старые экземпляры продолжают обслуживать Service.

**Фактический результат выполнения:** указать статус rollout и тег после rollback.

**Доказательства:** вывод kubectl rollout status, kubectl rollout history и текущий image Deployment.

## Задание 5. Диагностика ошибок

Намеренно указать несуществующий тег:

```powershell
kubectl set image deployment/employee-service app=employee-service:tag-does-not-exist
kubectl get pods -l app=employee-service
kubectl describe pod <ИМЯ_POD>
kubectl get events --sort-by=.lastTimestamp
```

При отсутствии образа с таким тегом Kubernetes не может создать рабочий контейнер. Новый Pod переходит в ImagePullBackOff или ErrImagePull. В секции Events команды kubectl describe pod отображается причина ошибки загрузки образа.

Восстановление:

```powershell
kubectl set image deployment/employee-service app=employee-service:1.0.0
kubectl rollout status deployment/employee-service
kubectl get pods -l app=employee-service
```

**Фактический результат выполнения:** записать обнаруженный статус Pod и сообщение из Events, затем подтвердить восстановление двух Ready Pod.

**Доказательства:** kubectl describe pod с Events и вывод после восстановления.

## Задание 6. Самостоятельное восстановление

```powershell
$oldPod = kubectl get pods -l app=employee-service -o jsonpath='{.items[0].metadata.name}'
$oldPod
kubectl delete pod $oldPod
kubectl get pods -l app=employee-service
```

Deployment управляет ReplicaSet, который поддерживает заданное желаемое состояние (desired state). После ручного удаления Pod ReplicaSet обнаруживает, что фактическое количество реплик меньше двух, и создаёт новый Pod. Имя нового Pod отличается от удалённого.

**Фактический результат выполнения:** указать имя удалённого Pod и имя созданного взамен.

**Доказательства:** вывод kubectl get pods до и после удаления.

## Задание 7. Индивидуальное задание — вариант 6: Ingress

### Установка NGINX Ingress Controller

Для kind используется подготовленный манифест контроллера:

```powershell
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.15.1/deploy/static/provider/kind/deploy.yaml
kubectl wait --namespace ingress-nginx --for=condition=ready pod --selector=app.kubernetes.io/component=controller --timeout=180s
kubectl get pods -n ingress-nginx
```

### Создание Ingress

```powershell
kubectl apply -f labs/lab11/ingress.yaml
kubectl get ingress employee-service
kubectl describe ingress employee-service
```

Ingress использует класс nginx и правило для хоста app.local. HTTP-запросы к корневому пути передаются на Service employee-service, порт 80, который направляет их в контейнер на порт 8080.

### Настройка hosts в Windows

Открыть Блокнот от имени администратора и добавить в файл C:\Windows\System32\drivers\etc\hosts:

```text
127.0.0.1 app.local
```

Затем выполнить:

```powershell
ipconfig /flushdns
curl.exe -i http://app.local/healthz
```

Ожидаемый результат — HTTP 200 и JSON {"status":"ok"}. Таким образом, запрос проходит по цепочке: hosts → локальный порт 80 → узел kind → NGINX Ingress Controller → Ingress rule app.local → ClusterIP Service → один из готовых Employee Service Pod.

**Фактический результат выполнения:** заполнить после проверки curl.exe.

**Доказательства:** вывод kubectl get pods -n ingress-nginx, kubectl get ingress и curl.exe http://app.local/healthz.

> Примечание по актуальности технологии: проект community ingress-nginx объявил о завершении сопровождения в марте 2026 года; после этого не планируются новые релизы и исправления безопасности. Контроллер применяется здесь для выполнения формулировки учебного задания, но не рекомендуется для новых production-систем.

## Очистка

После сохранения скриншотов и результатов:

```powershell
kubectl delete -f labs/lab11/ingress.yaml
kubectl delete -f labs/lab11/service.yaml
kubectl delete -f labs/lab11/deployment.yaml
kind delete cluster --name devops-lab
```

## Вывод

В ходе лабораторной работы подготовлены Kubernetes-манифесты для Employee Service: Deployment с двумя репликами, readinessProbe и livenessProbe, Service типа ClusterIP и Ingress с хостом app.local. Практические проверки масштабирования, rolling update/rollback, диагностики ImagePullBackOff и самовосстановления Pod, а также доступ через Ingress должны быть подтверждены фактическим выводом команд и скриншотами. Результаты выполнения следует внести в соответствующие разделы отчёта после прохождения шагов из labs/lab11/README.md.
