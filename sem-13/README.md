# Семинар 13. Docker Compose

[Сценарий для преподавателя: что говорить и какие команды показывать](TEACHER_NOTES.md).

Продолжение CMake/Docker-проекта из `sem-12/sem-12-sample-6`:
знакомый C++ `screamer` теперь принимает текст по HTTP. Перед ним стоит
новый Go-сервис, а Redis кеширует результаты на 60 секунд.
Это адаптация задания из конспекта: вместо отдельного каталога товаров
используем собственный C++ проект.

```text
curl / браузер
     │ localhost:18080
     ▼
 app (Go :8080) ── GET / SET EX ──► redis (:6379)
     │                               кеш с TTL
     │ POST /uppercase, только при MISS
     ▼
 screamer (C++ :8081)
     └── text_tools + logger + fmt

 app ── сеть red1 ──► screamer2 (C++ :8081)
                     второй экземпляр для демонстрации сети
```

Нужны работающий Docker Engine и Docker Compose v2+.
Go, CMake и компилятор на ноутбуке не нужны. Для первой сборки нужен интернет:
Docker скачивает образы и пакеты, CMake — cpp-httplib, Go — redigo.
Все команды ниже выполняются из `sem-13`.

## Быстрый запуск

```sh
cd sem-13
docker compose config
docker compose up --build -d --wait
docker compose ps
curl -i 'http://localhost:18080/api/uppercase?text=hello'
curl -i 'http://localhost:18080/api/uppercase?text=hello'
```

Оба ответа содержат `{"text":"hello","result":"HELLO"}`.
Первый запрос получает `X-Cache: MISS`, повторный — `X-Cache: HIT`.
Если пример уже запускали, сначала удалите его ключ командой из опыта ниже.
Можно открыть URL в браузере; для просмотра заголовков удобнее `curl -i`.
Для демонстрации используем латинские буквы: прежний `text_tools` выполняет
побайтовое ASCII-преобразование, а не Unicode uppercase для русского текста.

Если 18080 занят, выполните `HOST_PORT=18081 docker compose up --build -d --wait`
и обращайтесь к `localhost:18081`. Либо измените `HOST_PORT` в `.env`.
При ошибке соединения с Docker daemon сначала запустите вашу Docker VM / Docker Desktop.

## Что открывать на экране

| Файл | Что показать |
| --- | --- |
| `compose.yaml` | Четыре сервиса, три `build`, один готовый `image`, две сети и том |
| `app.env` | Адреса `redis:6379` и `http://screamer:8081` по именам сервисов |
| `.env` | Подстановка порта хоста в YAML; это не `env_file` приложения |
| `app/main.go` | `GET` из Redis → HTTP в C++ → `SET ... EX` |
| `screamer/app/main.cpp` | Новый HTTP endpoint вызывает прежний `seminar::to_upper` |
| `screamer/CMakeLists.txt` | Прежние библиотеки и тесты; cpp-httplib через FetchContent |
| Оба `Dockerfile` | Multi-stage: компиляторы остаются на этапе сборки |

Исходники предыдущих семинаров не требуются при сборке: здесь самостоятельная
копия C++ проекта. Версия cpp-httplib закреплена вместе с SHA256 архива.
`logger` сбрасывает вывод сразу, чтобы обращения были видны в логах контейнера.

## Сценарий показа на 20–30 минут

### 1. Один YAML вместо нескольких docker run

Откройте `compose.yaml` и проследите путь запроса на схеме.
С ноутбука опубликован только порт Go. `screamer` и `redis` доступны
в сети `red`, которую Compose создаёт автоматически.
Добавлена отдельная сеть `red1` со вторым C++ сервисом `screamer2`.
Go-сервис подключён к обеим сетям: через `red` он видит `redis` и `screamer`,
через `red1` — `screamer2`. У Redis и второго C++ сервиса нет общей сети.
По умолчанию Go обращается к `screamer`, как задано в `app.env`;
второй экземпляр демонстрирует отдельную сеть и не участвует в балансировке.
`app` ожидает готовности обоих C++ сервисов. Проверить второй можно так:

```sh
docker compose exec app wget -qO- http://screamer2:8081/health
```

Чтобы направить запросы во второй экземпляр, задайте в `app.env`
`SCREAMER_URL=http://screamer2:8081` и выполните `docker compose up -d --wait`.
Для сценариев отказа и smoke-проверки верните исходный адрес `screamer`.

`localhost` внутри `app` означает сам Go-контейнер; C++ находится по адресу
`screamer:8081`. Ни `ports`, ни `expose` для связи соседних сервисов не нужны.

```sh
docker compose exec app wget -qO- http://screamer:8081/health
docker compose exec redis redis-cli PING
docker compose logs --tail=20 app screamer
```

`depends_on` с `service_healthy` ждёт успешных проверок зависимостей при старте.
Это не постоянный контроль их доступности: позже зависимость может остановиться.
`/health` у Go и C++ проверяет только сам HTTP-процесс. Поэтому при отказе
зависимости Go остаётся healthy, но отдельные рабочие запросы возвращают ошибки.
`restart: on-failure` перезапускает завершившийся с ошибкой процесс Go;
ответ `502` или статус unhealthy сами по себе его не перезапускают.

### 2. Доказать работу кеша

Ключ для строки `hello` — `uppercase:` и SHA256 текста.
Ниже значение хеша уже вычислено, дополнительный инструмент не нужен.

```sh
KEY=uppercase:2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824
docker compose exec redis redis-cli DEL "$KEY"
curl -i 'http://localhost:18080/api/uppercase?text=hello'
curl -i 'http://localhost:18080/api/uppercase?text=hello'
docker compose exec redis redis-cli GET "$KEY"
docker compose exec redis redis-cli TTL "$KEY"
docker compose logs --since=1m screamer
```

Ожидаем `MISS`, затем `HIT`, запись в Redis и убывающий TTL.
В логах C++ появится одно новое `POST /uppercase`, а не два.
Healthcheck не пишет такую строку. Через 60 секунд снова будет `MISS`.
Другой текст создаёт другой ключ. Для пробелов и специальных символов:

```sh
curl -i -G --data-urlencode 'text=hello compose!' http://localhost:18080/api/uppercase
```

### 3. Остановить C++ и предсказать результат

Сначала заново наполните кеш и выберите новую строку для второго запроса:

```sh
docker compose exec redis redis-cli DEL "$KEY"
curl -s 'http://localhost:18080/api/uppercase?text=hello'
NEW_TEXT="uncached-$(date +%s)"
docker compose stop screamer
curl -i 'http://localhost:18080/api/uppercase?text=hello'
curl -i "http://localhost:18080/api/uppercase?text=$NEW_TEXT"
```

Проведите опыт до истечения TTL: `hello` даст `200` и `HIT`, новый текст — `502`.
После TTL даже `hello` требует обращения к C++ и тоже вернёт `502`.

```sh
docker compose start screamer
docker compose ps
curl -i "http://localhost:18080/api/uppercase?text=$NEW_TEXT"
```

Когда C++ снова принимает соединения, новый текст вернётся с `MISS`.
При остановке Redis запросы возвращают `503`, даже если C++ исправен:
в этом учебном примере кеш является обязательной зависимостью.

### 4. Том переживает контейнер

Для опыта с хранением используем отдельный ключ без TTL, чтобы результат
не зависел от скорости рассказа:

```sh
docker compose exec redis redis-cli SET seminar:message hello-volume
docker compose down
docker compose up -d --wait
docker compose exec redis redis-cli GET seminar:message
```

Получим `hello-volume`: Redis пишет AOF в `/data`, а этот путь подключён
к именованному тому `redis-data`. `down` удаляет контейнеры и сети, но сохраняет том.
Здесь исходники копируются в образы, bind mount не используется:
после изменения C++ или Go запускайте `docker compose up --build -d --wait`.

## Задание студентам на 15–20 минут

Выдайте папки `app`, `screamer`, `.env` и `app.env`; готовый `compose.yaml`
оставьте как эталон для последующего разбора.

1. Опишите сборку Go и двух экземпляров C++ из соответствующих папок.
2. Добавьте Redis, AOF и именованный том `/data`.
3. Передайте Go переменные через `env_file`; опубликуйте только его порт.
4. Добавьте сети `red` и `red1`, healthcheck и ожидание готовности Redis и обоих C++ сервисов.
5. Покажите `MISS → HIT`, TTL и результат запроса при выключенном C++.

Дополнительно: измените `CACHE_TTL` в `app.env` на 10 и примените
`docker compose up -d`. Старые ключи сохранят прежний TTL; удалите ключ `hello`
перед опытом. Почему здесь недостаточно `docker compose restart`?
Он перезапускает старый контейнер с прежними переменными окружения.

## Проверки и завершение

Тесты C++ запускаются при сборке образа. Автоматическая проверка всего стека
требует Python 3 на ноутбуке и уже запущенный Compose:

```sh
python3 scripts/smoke.py
# Если выбран другой порт:
APP_URL=http://localhost:18081 python3 scripts/smoke.py
```

Скрипт проверяет JSON, MISS/HIT, TTL, некорректный ввод, отказ C++ и Redis,
а затем восстановление. Он временно останавливает сервисы `screamer` и `redis`
этого проекта, поэтому запускайте его до демонстрации, а не одновременно с ней.
Для проверки установленного в примере TTL оставьте `CACHE_TTL=60`.

```sh
docker compose logs -f app screamer
# Ctrl+C завершает просмотр логов, контейнеры продолжат работать.
docker compose down
# Полный сброс, включая все данные учебного Redis:
docker compose down -v
```

Документация: [порядок запуска Compose](https://docs.docker.com/compose/how-tos/startup-order/),
[cpp-httplib](https://github.com/yhirose/cpp-httplib/tree/v0.18.3).
