FROM alpine:3.22 AS builder

RUN apk add --no-cache g++ cmake make fmt-dev
WORKDIR /app
COPY CMakeLists.txt ./
COPY include/ ./include/
COPY src/ ./src/
COPY app/ ./app/
COPY tests/ ./tests/

RUN cmake -S . -B build -DCMAKE_BUILD_TYPE=Release \
    && cmake --build build -j 4 \
    && ctest --test-dir build --output-on-failure

FROM alpine:3.22
RUN apk add --no-cache libstdc++ fmt
WORKDIR /app
COPY --from=builder /app/bin/screamer /app/bin/screamer
COPY --from=builder /app/lib/liblogger.so /app/lib/liblogger.so

ENTRYPOINT ["/app/bin/screamer"]
