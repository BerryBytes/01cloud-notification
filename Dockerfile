FROM golangci/golangci-lint:v2.16.0-alpine AS base

WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN go mod tidy

FROM base as lint
RUN golangci-lint run --timeout 10m0s ./...

FROM base as test
RUN go test -v -coverprofile=cover.out ./...
RUN go tool cover -func=cover.out

FROM base as builder
RUN CGO_ENABLED=0 GOOS=linux  go build -a -o main .

FROM alpine:3.20.3
RUN apk add --no-cache libc6-compat
WORKDIR /app
RUN touch .env
RUN addgroup -S app && adduser -S -G app app
COPY --from=builder --chown=app:app /app/main ./main
HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 CMD test -x /app/main || exit 1
USER app
CMD ["/app/main"]
