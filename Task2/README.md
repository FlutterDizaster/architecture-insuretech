# Задание 2. Динамическое масштабирование

## Про образ приложения

Образ из условия `ghcr.io/yandex-practicum/scaletestapp` сейчас не скачивается: реестр отвечает 403, страница пакета на GitHub отдаёт 404. Чтобы проверить масштабирование, я написал замену с тем же контрактом: порт 8080, `GET /` возвращает имя пода, `GET /metrics` отдаёт счётчик `http_requests_total`. Код лежит в `app/`. Каждый запрос на 10 секунд оставляет в памяти буфер 32 КБ, поэтому память пода растёт вместе с нагрузкой.

В манифесте оставлено имя образа из условия. Локально образ собирается прямо в minikube под этим именем, поэтому в Deployment стоит `imagePullPolicy: IfNotPresent`:

```bash
minikube image build -t ghcr.io/yandex-practicum/scaletestapp:latest app/
```

## Часть 1. Масштабирование по памяти

Файлы: `deployment.yaml`, `service.yaml`, `hpa-memory.yaml`, `locustfile.py`.

```bash
minikube start --addons=metrics-server
kubectl apply -f deployment.yaml -f service.yaml -f hpa-memory.yaml
minikube service scaletestapp --url
locust -f locustfile.py --headless -u 400 -r 0.7 --run-time 14m -H <адрес из предыдущей команды>
kubectl get hpa scaletestapp -w
```

Лимит памяти 30Mi, как в условии. Request я поставил 20Mi: HPA считает утилизацию от request, и порог 80% это 16Mi. При request, равном лимиту, порог был бы 24Mi, и поды падали по OOM раньше, чем HPA успевал добавить реплики (так и вышло в первом прогоне).

В `locustfile.py` к коду из условия я добавил заголовок `Connection: close`. Без него Locust держит соединения открытыми, и почти все запросы остаются на первом поде, сколько бы реплик ни появилось.

Результат в `logs/hpa-memory.log` (состояние HPA каждые 15 секунд) и `logs/locust-memory.txt`. Нагрузка за 10 минут выросла до 400 пользователей, это около 130 запросов в секунду. Число реплик выросло с 1 до 10, перезапусков подов не было, ошибок в Locust 0 из 73 820 запросов.

## Часть 2. Масштабирование по RPS

Файлы: `prometheus-values.yaml`, `servicemonitor.yaml`, `prometheus-adapter-values.yaml`, `hpa-rps.yaml`.

```bash
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack -n monitoring --create-namespace -f prometheus-values.yaml
kubectl apply -f servicemonitor.yaml
helm install prometheus-adapter prometheus-community/prometheus-adapter -n monitoring -f prometheus-adapter-values.yaml
kubectl get --raw "/apis/custom.metrics.k8s.io/v1beta1/namespaces/default/pods/*/http_requests_per_second"
kubectl apply -f hpa-rps.yaml
locust -f locustfile.py --headless -u 150 -r 2 --run-time 8m -H <адрес сервиса>
```

Prometheus собирает `http_requests_total` с подов через ServiceMonitor. Prometheus Adapter превращает счётчик в метрику `http_requests_per_second` (rate за минуту) и отдаёт её в API кастомных метрик Kubernetes. HPA держит в среднем 10 запросов в секунду на под.

В `hpa-rps.yaml` метрика описана как `type: Pods`, а не `External`, как в примере из урока. Правило адаптера привязывает метрику к поду, и она попадает в `custom.metrics.k8s.io`. `External` ищет метрику в `external.metrics.k8s.io`, там её нет.

`hpa-rps.yaml` заменяет `hpa-memory.yaml`: у обоих манифестов одно имя, два HPA на один Deployment мешали бы друг другу.

Скриншоты Prometheus лежат в `screenshots/`: приложение в Targets, метрика `http_requests_total` по подам и график запросов в секунду. Лог масштабирования в `logs/hpa-rps.log`, итог Locust в `logs/locust-rps.txt`.

150 пользователей дали около 46 запросов в секунду. HPA за две минуты поднял число реплик с 1 до 6, после этого на каждый под приходилось около 8 запросов в секунду. Ошибок 0 из 22 118 запросов. На графике видно, как нагрузка первого пода расходится по новым подам и выравнивается.
