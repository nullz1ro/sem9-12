#include "seminar/logger.hpp"
#include "seminar/text_tools.hpp"

#include <fmt/format.h>

#include <string>

int main() {
    std::string message = seminar::to_upper("hello from cmake");
    message = seminar::add_exclamation(message);

    seminar::log_message(
        fmt::format("{} | powered by {}", message, "fmt")
    );

    return 0;
}
