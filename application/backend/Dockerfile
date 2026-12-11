FROM golang:1.26-alpine

ENV CGO_ENABLED=0

ARG VERSION=dev
ARG COMMIT=unknown
ARG SHORT=unknown

LABEL org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}"

WORKDIR /app

# Download modules first so this layer is cached between code changes
COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ .

RUN go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.shortCommit=${SHORT}" \
    -o /app/area-server .

EXPOSE 8080

CMD ["/app/area-server"]
