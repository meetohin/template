ARG SERVICE_NAME=service

FROM golang:1.26.1-alpine AS builder

ARG SERVICE_NAME

WORKDIR /app

RUN apk add --no-cache git ca-certificates

COPY vendor ./vendor
COPY go.mod go.sum ./

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -mod=vendor \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o /bin/${SERVICE_NAME}-server \
    ./cmd/server

FROM alpine:3.19

ARG SERVICE_NAME=service
ENV SERVICE_NAME=${SERVICE_NAME}
ENV CONFIG_PATH=/etc/${SERVICE_NAME}/local.yaml
ENV ENV=local

RUN addgroup -S ${SERVICE_NAME} && adduser -S ${SERVICE_NAME} -G ${SERVICE_NAME}

COPY --from=builder /bin/${SERVICE_NAME}-server /usr/local/bin/${SERVICE_NAME}-server

COPY --chown=${SERVICE_NAME}:${SERVICE_NAME} config/*.yaml /etc/${SERVICE_NAME}/

USER ${SERVICE_NAME}

EXPOSE 8080 8081

HEALTHCHECK --interval=5s --timeout=3s --start-period=10s --retries=5 \
    CMD wget -q --spider http://127.0.0.1:8081/healthz || exit 1

ENTRYPOINT ${SERVICE_NAME}-server
