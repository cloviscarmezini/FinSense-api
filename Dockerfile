# Estágio 1: Build
FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/finsense-api ./cmd/api && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/bin/finsense-migrate ./cmd/migrate

# Estágio 2: Imagem Final Mínima e Segura
FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -S finsense && adduser -S finsense -G finsense

COPY --from=builder /app/bin/finsense-api /app/finsense-api
COPY --from=builder /app/bin/finsense-migrate /app/finsense-migrate
COPY --from=builder /app/docs /app/docs

RUN chown -R finsense:finsense /app

USER finsense

EXPOSE 8080

ENTRYPOINT ["/app/finsense-api"]
