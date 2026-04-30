FROM golang:1.22-alpine AS build

WORKDIR /src
COPY . .
RUN go build -o /out/parser ./cmd/parser

FROM alpine:3.20

RUN adduser -D -u 10001 appuser
WORKDIR /app

COPY --from=build /out/parser /usr/local/bin/parser
USER appuser

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/parser"]
