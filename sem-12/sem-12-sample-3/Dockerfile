FROM alpine:3.22
WORKDIR /app
COPY . .

RUN printf '#!/bin/sh\necho "$@"\n' > /tmp/enter \
    && chmod +x /tmp/enter

CMD ["sh"]
