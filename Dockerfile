FROM golang:1.23.9-alpine as builder

RUN apk update && apk upgrade && \
    apk add --no-cache bash git openssh make tzdata

WORKDIR /app
COPY . .

# Create db/migrations directory in builder if it doesn't exist
RUN mkdir -p /app/db/migrations

RUN CGO_ENABLED=0 GOOS=linux go build -v -o ./bin/main ./cmd/

FROM alpine
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Create destination directory first
RUN mkdir -p /app/db

# Copy with absolute paths
COPY --from=builder /app/bin/main .
COPY --from=builder /app/docs .
COPY --from=builder /app/db/migrations /app/db/migrations

CMD ["/app/main"]