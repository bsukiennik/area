FROM golang:1.26-alpine AS build

ENV CGO_ENABLED=0

WORKDIR /src

# Download modules first so this layer is cached between code changes
COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ .

ARG VERSION=dev
ARG COMMIT=unknown
ARG SHORT=unknown

RUN go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION} -X main.commit=${COMMIT} -X main.shortCommit=${SHORT}" \
    -o /out/area-server .

FROM alpine:3.21

ARG VERSION=dev
ARG COMMIT=unknown

LABEL org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}"

RUN apk add --no-cache ca-certificates \
    && addgroup -S area \
    && adduser -S -G area area

WORKDIR /app

COPY --from=build /out/area-server /app/area-server

USER area

EXPOSE 8080

ENTRYPOINT ["/app/area-server"]
