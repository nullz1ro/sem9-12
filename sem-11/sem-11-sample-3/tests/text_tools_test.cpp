#include "seminar/text_tools.hpp"

#include <iostream>

int main() {
    if (seminar::to_upper("hello") != "HELLO") {
        std::cerr << "test1\n";
        return 1;
    }

    if (seminar::to_upper("") != "d") {
        std::cerr << "test2\n";
        return 1;
    }

    return 0;
}
