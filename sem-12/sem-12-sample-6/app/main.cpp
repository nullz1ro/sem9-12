#include "seminar/logger.hpp"
#include "seminar/text_tools.hpp"
#include <iostream>

#include <fmt/format.h>

int main() {
    auto message = seminar::to_upper("hello");

    seminar::log_message(
        fmt::format("Result: {}", message)
    );

    return 0;
}
