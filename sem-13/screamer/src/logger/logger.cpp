#include "seminar/logger.hpp"

#include <iostream>

namespace seminar {

void log_message(std::string_view message) {
    std::cout << "[LOG                ] " << message << std::endl;
}

}
