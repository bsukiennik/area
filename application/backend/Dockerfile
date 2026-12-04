FROM golang:1.26-alpine

ENV CGO_ENABLED=0

WORKDIR /app

# Download modules first so this layer is cached between code changes
COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ .

EXPOSE 8080

CMD ["go", "run", "."]
