FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o ratelimit ./cmd/server/main.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/ratelimit .

RUN ls -la /app

EXPOSE 8080

CMD ["/app/ratelimit"]
