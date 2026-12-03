# Семинар 12

Тот же CMake-проект в Docker. Нужен работающий Docker; компилятор и fmt
на хосте не требуются. Команды выполняются из `sem-12`.

## Сборка и запуск

Подставьте номер примера от 1 до 6:

```sh
n=6
docker build -t sem12-sample-$n ./sem-12-sample-$n
docker run --rm sem12-sample-$n
```

Поведение текущих Dockerfile:

| Пример | Результат обычного запуска |
| --- | --- |
| 1 | Нет права исполнения `/tmp/enter`; в скрипте также опечатка `ech` |
| 2 | Запускается `sh`, без stdin сразу завершается |
| 3 | Запускается `sh`, без stdin сразу завершается |
| 4 | Приложение печатает `Result: HELLO` с префиксом логгера |
| 5 | В scratch нет динамического загрузчика и библиотек |
| 6 | Приложение печатает `Result: HELLO` с префиксом логгера |

В примере 3 скрипт можно вызвать явно:

```sh
docker run --rm sem12-sample-3 /tmp/enter a b
docker run --rm -it sem12-sample-3
```

В примере 5 запуск бинарника завершится ошибкой:
в scratch нет динамического загрузчика и библиотек.

```sh
docker run --rm --entrypoint /screamer sem12-sample-5
```

Запуск приложения в примере 6 и проверка зависимостей:

```sh
docker run --rm --entrypoint /app/bin/screamer sem12-sample-6
docker run --rm --entrypoint ldd sem12-sample-6 /app/bin/screamer
```

Тесты выполняются при сборке образов 4–6. Повторный запуск тестов в образе 4:

```sh
docker run --rm --entrypoint ctest sem12-sample-4 --test-dir /app/build --output-on-failure
```

В образе 4 остаются инструменты сборки и тесты. В образ 6 копируются только
приложение и logger, а остальные зависимости ставятся пакетами. Поэтому
проверять тесты нужно на этапе сборки, до копирования файлов.

## Работа с контейнером

```sh
docker run -d --name sem12-runtime --entrypoint top sem12-sample-6 -b
docker ps
docker exec sem12-runtime /app/bin/screamer
docker exec -it sem12-runtime /bin/sh
```

Выйдите из shell командой `exit`, затем:

```sh
docker logs --tail 20 sem12-runtime
docker stop sem12-runtime
docker ps -a
docker start sem12-runtime
docker stop sem12-runtime
docker rm sem12-runtime
```

Слои и размер образа:

```sh
docker image history sem12-sample-6
docker image ls
```
