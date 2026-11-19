# Семинар 10

Вместо Makefile используем CMake. `text_tools` собирается статически,
`logger` - динамически, fmt 11.2.0 скачивается через FetchContent.
`first_example.txt` - начальный вариант CMakeLists.txt.

Нужны CMake 3.20+, компилятор C++17, Make, Git и доступ к GitHub.
Из папки `sem-10`:

```sh
cmake -S . -B build -DCMAKE_BUILD_TYPE=Debug
cmake --build build -j 4
./bin/screamer
```

Вывод: `[LOG] HELLO FROM CMAKE! | powered by fmt`.

Если повторить сборку без изменений, компилятор не будет вызван заново.
После изменения `main.cpp` пересоберется приложение, а библиотеки останутся прежними.

Пересборка с командами компилятора:

```sh
cmake --build build --target clean
cmake --build build --verbose -j 4
```

Для Release:

```sh
cmake -S . -B build -DCMAKE_BUILD_TYPE=Release
cmake --build build -j 4
```

Динамические зависимости: `ldd bin/screamer` на Linux,
`otool -L bin/screamer` на macOS.
