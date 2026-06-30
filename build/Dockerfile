FROM golang:1.26.1 AS builder
WORKDIR /app
COPY ./go.mod go.sum ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN ls
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/main.go

FROM alpine:latest
RUN apk add --no-cache ca-certificates
WORKDIR /app/
COPY --from=builder /app/main ./main

ENV PORT 80
EXPOSE $CONTAINER_PORT

CMD ["./main"]