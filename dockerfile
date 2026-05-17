FROM golang:1.22 AS builder

WORKDIR /app
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler .

FROM ubuntu:latest

WORKDIR /app
COPY --from=builder /app/scheduler .
COPY web/ ./web/

EXPOSE 7540

ENV TODO_PORT=7540
ENV TODO_DBFILE=/data/scheduler.db

CMD ["./scheduler"]