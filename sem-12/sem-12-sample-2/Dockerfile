FROM alpine:3.22
WORKDIR /app
COPY . .

RUN printf '#!/bin/sh\necho "$@"\n' > /tmp/enter
RUN chmod +x /tmp/enter

ENTRYPOINT ["sh"]
