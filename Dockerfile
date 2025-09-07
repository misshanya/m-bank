FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

ENV GOCACHE=/root/.cache/go-build
RUN --mount=type=cache,target="/root/.cache/go-build" go build -o service ./cmd/

FROM alpine:3.22 AS runner

WORKDIR /app

COPY --from=builder /app/service ./service

RUN addgroup -S service && adduser -S service -G service
USER service

CMD ["./service"]
