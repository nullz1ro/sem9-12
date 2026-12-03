FROM alpine:3.22 AS build
RUN apk add --no-cache g++ cmake make fmt-dev ca-certificates
WORKDIR /src
COPY . .
RUN cmake -S . -B build -DCMAKE_BUILD_TYPE=Release \
    && cmake --build build -j 4 \
    && ctest --test-dir build --output-on-failure

FROM alpine:3.22
RUN apk add --no-cache libstdc++ fmt
WORKDIR /src
COPY --from=build /src/bin/screamer ./bin/screamer
COPY --from=build /src/lib/liblogger.so ./lib/liblogger.so
ENV LD_LIBRARY_PATH=/src/lib
EXPOSE 8081
ENTRYPOINT ["/src/bin/screamer"]
