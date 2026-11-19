FROM alpine:3.22
WORKDIR /app
COPY . .

RUN printf '#!/bin/bash\nech "$@"\n' > /tmp/enter

ENTRYPOINT ["/tmp/enter"]
CMD ["a", "b"]
