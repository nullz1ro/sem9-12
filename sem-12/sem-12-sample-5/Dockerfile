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

FROM scratch
COPY --from=builder /app/bin/screamer /screamer
ENTRYPOINT ["/screamer"]
