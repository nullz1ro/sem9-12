add_library(
    text_tools
    STATIC
    text_tools.cpp
    exclamation.cpp
)

target_link_libraries(text_tools PUBLIC project_headers)
