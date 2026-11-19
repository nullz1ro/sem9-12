#include "seminar/text_tools.hpp"

#include <iostream>

int main() {
    if (seminar::to_upper("hello") != "HELLO") {
        std::cerr << "Lowercase conversion failed\n";
        return 1;
    }

    if (seminar::to_upper("") != "") {
        std::cerr << "Empty string test failed\n";
        return 1;
    }

    return 0;
}
