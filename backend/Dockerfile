FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN GOPROXY=https://goproxy.cn,direct go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o bullet-hell-server .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/bullet-hell-server .

EXPOSE 8080

CMD ["./bullet-hell-server"]
