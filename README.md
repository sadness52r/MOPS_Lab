# MOPS_Lab

## Запуск с ELK Stack

Нужен Docker Desktop с Linux containers. Для всего проекта выделите Docker около 6 ГБ RAM.

При первом запуске из каталога `MOPS_Lab`:

```powershell
Copy-Item .env.example .env
Copy-Item config.yml.example config.yml
```

Если эти файлы уже существуют, сохраните текущие настройки. В `.env` задайте
RabbitMQ пользователя, отличного от `guest`, например `RABBIT_USER=mops` и
`RABBIT_PASSWORD=mops_password` (при уже созданном RabbitMQ volume смена переменных
не меняет существующие учётные записи).

```powershell
docker compose up -d --build
docker compose ps
docker compose logs -f --tail=100 logstash
```

Первый старт ELK может занять несколько минут. Kibana: http://localhost:5601.
В Kibana откройте **Stack Management → Data Views → Create data view**:

- Name: `MOPS logs`
- Index pattern: `mops-logs-*`
- Timestamp field: `@timestamp`

Затем откройте **Discover**, выберите `MOPS logs` и период Last 15 minutes.
Примеры KQL: `service.name : "iot_controller"`, `log.level : "ERROR"`,
`thing_id : 42`. Индекс появится после первых логов приложения.

## Как передаются логи

`Go services → JSON files (app_logs volume) → Logstash → Elasticsearch → Kibana`.

Три Go-сервиса используют `log/slog`, пишут JSON в stdout и отдельные файлы
в `/var/log/mops`. События содержат время, уровень и имя сервиса; ошибки — поле
`error`, события телеметрии — `thing_id`. Logstash преобразует поля в
`@timestamp`, `log.level`, `service.name`, `message` и сохраняет в ежедневные
индексы `mops-logs-YYYY.MM.dd`. Логи MongoDB/RabbitMQ в этот поток не входят.

Настройки логирования задаются в `config.yml`:

```yaml
logging:
  level: INFO
  dir: /var/log/mops
```

Без `level` используется `INFO`, пустой `dir` оставляет только stdout.
Для ELK сохраняйте `dir: /var/log/mops`: этот каталог подключён к общему volume.
`LOG_LEVEL` и `LOG_DIR` из окружения больше не используются.
Версия ELK закреплена в образах Elasticsearch, Logstash и Kibana в `docker-compose.yml`: `9.2.1`.

Уровни: `DEBUG`, `INFO`, `WARN`, `ERROR`. `DEBUG` включает успешные отправки,
приём телеметрии и результаты правил; при `INFO` остаются запуск и ошибки.
После изменения настроек примените `docker compose up -d --build`.
Все компоненты ELK используют одну версию.

Файлы и индексы сохраняются в Docker volumes, позиции чтения и дисковая очередь
Logstash также сохраняются: Logstash может догнать поток после перезапуска.
Доставка не гарантирует отсутствие дублей при авариях.
Docker stdout ограничен 3 файлами по 10 МБ на сервис. Исходные JSON-файлы
и индексы Elasticsearch пока не имеют автоматической очистки: контролируйте
место на диске при длительных прогонах.

Это локальная учебная конфигурация: авторизация Elasticsearch отключена,
порты Elasticsearch и Kibana опубликованы только на `127.0.0.1`.

Проверка Elasticsearch и наличия логов:

```powershell
Invoke-RestMethod 'http://localhost:9200/_cluster/health'
Invoke-RestMethod 'http://localhost:9200/mops-logs-*/_count'
docker compose logs --tail=100 elasticsearch logstash kibana
```

Если Elasticsearch сообщает о недостаточном `vm.max_map_count`, увеличьте его
в Linux VM Docker Desktop до значения из сообщения Elasticsearch и повторите запуск.

Остановка с сохранением данных: `docker compose down`.
Команда `docker compose down -v` удаляет **все** volumes проекта, включая MongoDB,
RabbitMQ и накопленные логи.

## Запуск и метрики

1. Скопируйте `.env.example` в `.env`, а `config.yml.example` в `config.yml`, если этих файлов ещё нет.
2. При необходимости измените параметры и пароль Grafana в `.env`.
3. Из каталога `MOPS_Lab` выполните `docker compose up -d --build`.

- Grafana: http://localhost:3000 — по умолчанию `admin` / `admin`.
- Дашборд **MOPS → MOPS Overview**: http://localhost:3000/d/mops-overview
- Prometheus: http://localhost:9090 — проверьте состояние сервисов в **Status → Target health**: все должны быть `UP`.

Источник Prometheus и дашборд создаются автоматически. Prometheus опрашивает `/metrics` каждого Go-сервиса на внутреннем порту `9091` каждые 15 секунд. Этот порт не публикуется на хост. Интерфейсы мониторинга доступны только на localhost. Данные Prometheus (15 дней) и Grafana сохраняются в Docker volumes.

Дашборд показывает доступность сервисов, частоту HTTP-запросов по кодам ответа, p95 задержки приёма телеметрии, отправки симулятора, обработку сообщений, результаты правил, память процессов и число горутин. Графики скорости заполняются после нескольких опросов. До первого события соответствующая серия может отсутствовать.

| Метрика | Значение |
| --- | --- |
| `mops_http_requests_total{method,code}` | Запросы к endpoint приёма телеметрии |
| `mops_http_request_duration_seconds` | Гистограмма длительности этих запросов |
| `mops_simulator_messages_total{outcome}` | Попытки отправки: success / error |
| `mops_rule_messages_total{outcome}` | Сообщения: processed (после Ack), invalid, error |
| `mops_rule_results_total{status}` | Сохранённые результаты: accepted / declined |

Результат правила считается после записи в MongoDB; повторная доставка может увеличить этот счётчик повторно. HTTP-метрики относятся к зарегистрированному POST-маршруту телеметрии. Метрики Go и процесса предоставляет официальный клиент Prometheus.

При запуске вне Docker задайте разный `METRICS_ADDRESS` для каждого процесса (например, `:9091`, `:9092`, `:9093`) и обновите targets в `docker/prometheus/prometheus.yml`. По умолчанию каждый процесс использует `:9091`.

`GRAFANA_ADMIN_USER` и `GRAFANA_ADMIN_PASSWORD` инициализируют администратора при первом запуске с пустым volume; изменение `.env` не меняет пароль в существующей базе Grafana.
