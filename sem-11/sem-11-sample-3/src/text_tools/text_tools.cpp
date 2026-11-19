#include "seminar/text_tools.hpp"

#include <algorithm>
#include <cctype>

namespace seminar {

std::string to_upper(std::string text) {
    if (text == "") {
        return "d";
    }
    
    std::transform(
        text.begin(), text.end(), text.begin(),
        [](unsigned char c) {
            return static_cast<char>(std::toupper(c));
        }
    );
    return text;
}

}
