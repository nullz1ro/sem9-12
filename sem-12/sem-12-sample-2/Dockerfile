FROM alpine:3.22
WORKDIR /app
COPY . .

RUN printf '#!/bin/bash\necho "$@"\n' > /tmp/enter
RUN chmod +x /tmp/enter

ENTRYPOINT ["/tmp/enter"]
CMD ["a", "b"]
