# Семинар 9

Динамическая библиотека logger, ее замена без пересборки приложения и deb-пакет.
Команды рассчитаны на Linux с g++, Make и dpkg. Выполняются из `sem-9`.

## Библиотека и приложение

```sh
make -C logger-seminar/dep-v1
make -C logger-seminar/binary LOGGER_DIR=../dep-v1
LD_LIBRARY_PATH="$PWD/logger-seminar/dep-v1" ./logger-seminar/binary/screamer
```

Подмена библиотеки версией 1.2 с тем же SONAME:

```sh
make -C logger-seminar/dep-v2
LD_LIBRARY_PATH="$PWD/logger-seminar/dep-v2" ./logger-seminar/binary/screamer
```

При втором запуске вывод изменится, хотя `screamer` мы не пересобирали.
Загрузчик находит другую реализацию библиотеки с тем же SONAME.

## Общий проект и пакет

```sh
cd logger-seminar/project
make
LD_LIBRARY_PATH="$PWD/build" ./build/screamer
LD_LIBRARY_PATH="$PWD/build" ldd build/screamer
make install PREFIX="$PWD/install"
make pack
```

Пакет появится в `dist/`. Установка и запуск:

```sh
sudo apt install ./dist/screamer_*.deb
sudo ldconfig
/usr/local/bin/screamer
```
