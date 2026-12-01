# Лабораторная работа №11 — Kubernetes, вариант 6

Вариант 6: Employee Service из корня репозитория. Развёртывание рассчитано на kind + Docker Desktop + NGINX Ingress Controller.

## Важные особенности именно этого приложения

- HTTP слушает порт 8080, gRPC — 9090.
- Реальный endpoint проверки здоровья — GET /healthz. В примере методички указан /health, но в исходном коде Employee Service такого маршрута нет. Поэтому readinessProbe и livenessProbe используют /healthz, иначе Pod не станет Ready и Ingress не сможет направлять на него трафик.
- Если DB_HOST не задан, приложение запускается с MemoryRepository. В этой лабораторной PostgreSQL в Kubernetes не разворачивается, поэтому данные сотрудников хранятся в памяти каждого Pod и не являются общими/постоянными. Для проверки Ingress используйте GET /healthz.
- Образ Employee Service собирается из корневого Dockerfile. Образ palindrome из labs/lab9 относится к отдельному учебному сервису и не является приложением варианта 6.

## 1. Проверка инструментов

В PowerShell:

```powershell
docker version
kind version
kubectl version --client
```

Убедитесь, что Docker Desktop запущен. Для установки kind и kubectl используйте официальные инструкции: https://kind.sigs.k8s.io/ и https://kubernetes.io/docs/tasks/tools/.

## 2. Сборка образа Employee Service

Из корня репозитория:

```powershell
docker build -t employee-service:1.0.0 .
docker image inspect employee-service:1.0.0 --format '{{.Id}}'
```

## 3. Создание локального кластера kind

Конфигурация kind-config.yaml заранее пробрасывает порты 80/443 на узел кластера и добавляет label ingress-ready=true для NGINX Ingress Controller.

Перед созданием проверьте, что порт 80 на Windows не занят:

```powershell
Get-NetTCPConnection -LocalPort 80 -State Listen -ErrorAction SilentlyContinue
```

Если вывод пустой, создайте кластер:

```powershell
kind create cluster --name devops-lab --config labs/lab11/kind-config.yaml
kubectl cluster-info
kubectl get nodes
```

Ожидаемое состояние узла — Ready.

## 4. Загрузка образа и Deployment

kind использует собственное хранилище образов, поэтому загрузите локальный образ:

```powershell
kind load docker-image employee-service:1.0.0 --name devops-lab
kubectl apply -f labs/lab11/deployment.yaml
kubectl get deployments
kubectl get pods -l app=employee-service -o wide
```

Дождитесь двух Ready Pod:

```powershell
kubectl rollout status deployment/employee-service
kubectl wait --for=condition=Ready pod -l app=employee-service --timeout=120s
```

## 5. Service

```powershell
kubectl apply -f labs/lab11/service.yaml
kubectl get services
kubectl get endpoints employee-service
```

Проверка через port-forward (в отдельном окне PowerShell оставьте команду работающей):

```powershell
kubectl port-forward svc/employee-service 8080:80
```

В другом окне:

```powershell
curl.exe -i http://localhost:8080/healthz
```

Ожидается HTTP 200 и JSON с полем status=ok. После проверки остановите port-forward сочетанием Ctrl+C.

## 6. Масштабирование

```powershell
kubectl scale deployment employee-service --replicas=4
kubectl get pods -l app=employee-service
kubectl scale deployment employee-service --replicas=2
kubectl get pods -l app=employee-service
```

Deployment создаёт два дополнительных Pod при увеличении числа реплик и удаляет лишние Pod при уменьшении. Service продолжает выбирать Pod по label app=employee-service.

## 7. Rolling update и rollback

Соберите второй тег того же приложения. Содержимое образа не меняется: меняется тег, чтобы продемонстрировать механизм смены версии Deployment без изменения исходного кода.

```powershell
docker tag employee-service:1.0.0 employee-service:1.1.0
kind load docker-image employee-service:1.1.0 --name devops-lab
kubectl set image deployment/employee-service app=employee-service:1.1.0
kubectl rollout status deployment/employee-service
kubectl rollout history deployment/employee-service
```

Откат:

```powershell
kubectl rollout undo deployment/employee-service
kubectl rollout status deployment/employee-service
kubectl get deployment employee-service -o jsonpath='{.spec.template.spec.containers[0].image}'
```

Ожидаемая версия после undo — employee-service:1.0.0. Стратегия maxUnavailable=0 и readinessProbe позволяют сначала дождаться готовности нового Pod, прежде чем удалять старый.

## 8. Диагностика ImagePullBackOff

Намеренно укажите несуществующий тег:

```powershell
kubectl set image deployment/employee-service app=employee-service:tag-does-not-exist
kubectl get pods -l app=employee-service -w
```

Когда новый Pod перейдёт в ImagePullBackOff или ErrImagePull, остановите watch сочетанием Ctrl+C. Получите имя Pod и изучите Events:

```powershell
kubectl get pods -l app=employee-service
kubectl describe pod <ИМЯ_POD>
kubectl get events --sort-by=.lastTimestamp
```

В Events должна быть причина невозможности загрузить указанный образ/тег. Верните существующий образ:

```powershell
kubectl set image deployment/employee-service app=employee-service:1.0.0
kubectl rollout status deployment/employee-service
kubectl get pods -l app=employee-service
```

## 9. Самовосстановление Deployment

```powershell
$oldPod = kubectl get pods -l app=employee-service -o jsonpath='{.items[0].metadata.name}'
$oldPod
kubectl delete pod $oldPod
kubectl get pods -l app=employee-service -w
```

После появления нового Pod остановите watch через Ctrl+C и проверьте:

```powershell
kubectl get pods -l app=employee-service
kubectl get deployment employee-service
```

Deployment поддерживает desired state: после ручного удаления одного Pod контроллер ReplicaSet создаёт замену, чтобы снова обеспечить две реплики.

## 10. Установка NGINX Ingress Controller

Установите Ingress NGINX manifest для kind:

```powershell
kubectl apply -f https://raw.githubusercontent.com/kubernetes/ingress-nginx/controller-v1.15.1/deploy/static/provider/kind/deploy.yaml
kubectl wait --namespace ingress-nginx --for=condition=ready pod --selector=app.kubernetes.io/component=controller --timeout=180s
kubectl get pods -n ingress-nginx
```

Примечание: проект community ingress-nginx объявлен выведенным из эксплуатации в марте 2026 года; новые исправления и релизы больше не планируются. В этой работе он используется только потому, что прямо указан в индивидуальном задании. Не используйте эту установку как основу нового production-развёртывания.

## 11. Ingress для app.local (вариант 6)

```powershell
kubectl apply -f labs/lab11/ingress.yaml
kubectl get ingress employee-service
kubectl describe ingress employee-service
```

Откройте Блокнот от имени администратора и добавьте в файл C:\Windows\System32\drivers\etc\hosts строку:

```text
127.0.0.1 app.local
```

Не создавайте повторные одинаковые строки. Затем обновите DNS-кэш:

```powershell
ipconfig /flushdns
```

Проверьте Ingress через имя хоста:

```powershell
curl.exe -i http://app.local/healthz
```

Ожидается HTTP 200 и JSON {"status":"ok"}. В браузере также можно открыть http://app.local/healthz.

## 12. Полезные команды диагностики

```powershell
kubectl get all
kubectl get ingress
kubectl get events --sort-by=.lastTimestamp
kubectl logs deployment/employee-service
kubectl describe deployment employee-service
kubectl describe pods -l app=employee-service
```

## 13. Очистка после сохранения доказательств

Сначала сохраните скриншоты/выводы команд для отчёта. Затем удалите ресурсы и кластер:

```powershell
kubectl delete -f labs/lab11/ingress.yaml
kubectl delete -f labs/lab11/service.yaml
kubectl delete -f labs/lab11/deployment.yaml
kind delete cluster --name devops-lab
```
