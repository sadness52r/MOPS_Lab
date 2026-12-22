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
