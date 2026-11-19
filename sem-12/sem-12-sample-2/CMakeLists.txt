cmake_minimum_required(VERSION 3.20)

project(CMakeSeminar VERSION 1.0 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

set(CMAKE_ARCHIVE_OUTPUT_DIRECTORY
    "${PROJECT_SOURCE_DIR}/lib"
)

set(CMAKE_LIBRARY_OUTPUT_DIRECTORY
    "${PROJECT_SOURCE_DIR}/lib"
)

set(CMAKE_RUNTIME_OUTPUT_DIRECTORY
    "${PROJECT_SOURCE_DIR}/bin"
)

find_package(fmt CONFIG REQUIRED)

add_library(project_headers INTERFACE)

target_include_directories(project_headers INTERFACE
    "${PROJECT_SOURCE_DIR}/include"
)


add_library(text_tools STATIC
    src/text_tools/text_tools.cpp
    src/text_tools/exclamation.cpp
)

target_link_libraries(text_tools PUBLIC
    project_headers
)

add_library(logger SHARED
    src/logger/logger.cpp
)

target_link_libraries(logger PUBLIC
    project_headers
)


add_executable(screamer
    app/main.cpp
)

target_link_libraries(screamer PRIVATE
    text_tools
    logger
    fmt::fmt
)

enable_testing()

add_executable(text_tools_test
    tests/text_tools_test.cpp
)

target_link_libraries(text_tools_test PRIVATE
    text_tools
)

add_test(
    NAME text_tools_test
    COMMAND text_tools_test
)

install(
    TARGETS text_tools logger

    ARCHIVE DESTINATION lib
    LIBRARY DESTINATION lib
)

install(
    DIRECTORY include/seminar
    DESTINATION include
)
