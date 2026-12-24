FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download
COPY cmd/api/ ./cmd/api/
COPY internal/ ./internal/
COPY pkg/ ./pkg/
RUN CGO_ENABLED=0 go build -trimpath -o /blog ./cmd/api && mkdir /data

FROM scratch
ARG APP_UID=1000
COPY --from=builder /blog /blog
COPY --from=builder --chown=${APP_UID}:${APP_UID} /data /data
USER ${APP_UID}:${APP_UID}
ENV DATA_DIR=/data LOGS_FILE=/data/logs.txt
EXPOSE 8080
ENTRYPOINT ["/blog"]
