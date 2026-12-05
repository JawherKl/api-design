FROM golang:1.24-alpine
WORKDIR /app
COPY . .
RUN go mod tidy && \
    ls -la /app && \
    go build -o main ./cmd/main.go
CMD ["./main"]
