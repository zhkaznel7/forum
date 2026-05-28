FROM golang:1.25-alpine AS builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 go build -o forum .

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/forum .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/internal/db/migrations ./internal/db/migrations

EXPOSE 8080
CMD ["./forum"]