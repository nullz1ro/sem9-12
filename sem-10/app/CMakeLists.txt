add_executable(screamer main.cpp)

target_link_libraries(screamer PRIVATE text_tools logger fmt::fmt)
