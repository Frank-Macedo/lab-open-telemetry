# -------- STAGE 1 - build --------
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build AppCepValidator
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o cep-validator ./AppCepValidator/cmd

# Build AppForecast
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -o forecast ./AppForecast/cmd/app


# -------- STAGE 2 - runtime --------
FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/cep-validator .
COPY --from=builder /app/forecast .

EXPOSE 8080
EXPOSE 8081

CMD ["./cep-validator"]