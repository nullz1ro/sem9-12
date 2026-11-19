# Семинар 11

Четыре версии проекта: ручной поиск fmt, find_package, тесты и установка.
Нужны CMake 3.20+, Make, компилятор C++17 и fmt.

Зависимости на macOS:

```sh
brew install cmake fmt
```

На Ubuntu / Debian:

```sh
sudo apt install build-essential cmake libfmt-dev
```

Из `sem-11` перейдите в нужный пример:

```sh
cd sem-11-sample-1
cmake -S . -B build -DCMAKE_BUILD_TYPE=Debug
```

На macOS для настройки укажите путь к fmt:

```sh
cmake -S . -B build -DCMAKE_BUILD_TYPE=Debug -DCMAKE_PREFIX_PATH="$(brew --prefix fmt)"
```

Сборка и запуск одинаковые для всех четырех примеров:

```sh
cmake --build build -j 4
./bin/screamer
```

Вывод: `[LOG                ] Result: HELLO`.

В первых двух примерах меняется только способ подключения fmt.
Результат запуска должен остаться тем же.

В примерах 3 и 4 есть тесты:

```sh
ctest --test-dir build --output-on-failure
```

В примере 4 можно установить библиотеки и заголовки:

```sh
cmake --install build --prefix "$PWD/install"
find install -type f
```

Приложение и fmt этими правилами не устанавливаются.
