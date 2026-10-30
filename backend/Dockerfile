FROM --platform=$BUILDPLATFORM golang:1.27.1-alpine AS builder
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/provision-portal-user ./cmd/provision-portal-user

FROM alpine:3.22
RUN apk add --no-cache poppler-utils && addgroup -S app && adduser -S app -G app
RUN mkdir -p /var/lib/satusnsu/admin-data && chown app:app /var/lib/satusnsu/admin-data
COPY --from=builder /out/api /usr/local/bin/api
COPY --from=builder /out/provision-portal-user /usr/local/bin/provision-portal-user
USER app
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget -qO- http://127.0.0.1:8080/healthz >/dev/null || exit 1
ENTRYPOINT ["/usr/local/bin/api"]
