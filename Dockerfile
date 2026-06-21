FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o currency-forum ./main.go

FROM alpine:3.22

WORKDIR /app

COPY --from=builder /app/currency-forum ./currency-forum
COPY config ./config
COPY web ./web
COPY docs ./docs

EXPOSE 3000

CMD ["./currency-forum"]
