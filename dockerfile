FROM golang:1.25.4 AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/scheduler .
COPY web/ ./web/

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db
ENV TODO_PASSWORD=

CMD ["./scheduler"]