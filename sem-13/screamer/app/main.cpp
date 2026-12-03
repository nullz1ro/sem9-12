#include "seminar/logger.hpp"
#include "seminar/text_tools.hpp"
#include <fmt/format.h>
#include <httplib.h>

int main() {
    httplib::Server server;
    server.set_payload_max_length(4096);
    server.Get("/health", [](const auto&, auto& res) {
        res.set_content("ok\n", "text/plain");
    });
    server.Post("/uppercase", [](const auto& req, auto& res) {
        if (req.body.empty()) {
            res.status = 400;
            res.set_content("text is required\n", "text/plain");
            return;
        }
        auto result = seminar::to_upper(req.body);
        seminar::log_message(fmt::format("POST /uppercase: {} bytes", req.body.size()));
        res.set_content(result, "text/plain; charset=utf-8");
    });
    seminar::log_message("screamer HTTP API listening on :8081");
    return server.listen("0.0.0.0", 8081) ? 0 : 1;
}
