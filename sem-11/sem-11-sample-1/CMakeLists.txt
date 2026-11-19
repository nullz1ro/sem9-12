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

find_library(FMT_LIBRARY
    NAMES fmt
    REQUIRED
)

message(STATUS "FMT_LIBRARY = ${FMT_LIBRARY}")

find_path(FMT_INCLUDE_DIR
    NAMES fmt/format.h
    REQUIRED
)

message(STATUS "FMT_INCLUDE_DIR = ${FMT_INCLUDE_DIR}")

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
)

target_include_directories(screamer PRIVATE
    "${FMT_INCLUDE_DIR}"
)

target_link_libraries(screamer PRIVATE
    "${FMT_LIBRARY}"
)
