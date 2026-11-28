ARG BUILD_FROM=ghcr.io/home-assistant/amd64-base@sha256:d4d8bc2b0b4b6158a2c8c863f2a4d20e84d98f829724bf34c3b165f8e3cee33f
FROM --platform=$BUILDPLATFORM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

ARG TARGETARCH
ARG TARGETVARIANT

RUN apk add --no-cache ca-certificates git tzdata

WORKDIR /src/GoSungrow
COPY go.mod go.sum main.go ./
COPY cmd ./cmd
COPY cmdHassio ./cmdHassio
COPY defaults ./defaults
COPY iSolarCloud ./iSolarCloud

RUN go mod download

RUN set -eux; \
    export GOOS=linux; \
    case "${TARGETARCH}" in \
      amd64) export GOARCH=amd64 ;; \
      arm64) export GOARCH=arm64 ;; \
      arm) export GOARCH=arm; export GOARM="${TARGETVARIANT#v}"; [ -n "${GOARM}" ] || export GOARM=7 ;; \
      "") export GOARCH="$(go env GOARCH)" ;; \
      *) echo "unsupported TARGETARCH: ${TARGETARCH}" >&2; exit 1 ;; \
    esac; \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/GoSungrow .

FROM ${BUILD_FROM}

ARG BUILD_ARCH
ARG BUILD_DESCRIPTION="Sungrow iSolarCloud MQTT bridge for Home Assistant"
ARG BUILD_NAME="GoSungrow"
ARG BUILD_VERSION

LABEL \
  io.hass.name="${BUILD_NAME}" \
  io.hass.description="${BUILD_DESCRIPTION}" \
  io.hass.arch="${BUILD_ARCH}" \
  io.hass.type="addon" \
  io.hass.version="${BUILD_VERSION}" \
  org.opencontainers.image.source="https://github.com/roth-andreas/gosungrow-home-assistant"

ENV HOME=/data \
    GOSUNGROW_CONFIG=/data/.GoSungrow/config.json \
    GOSUNGROW_ASSET_DIR=/opt/gosungrow/assets

COPY --from=builder /out/GoSungrow /usr/local/bin/GoSungrow
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY addon/gosungrow/run.sh /run.sh
COPY addon/gosungrow/recovery_policy.sh /usr/local/lib/gosungrow/recovery_policy.sh
COPY addon/gosungrow/configuration.sh /usr/local/lib/gosungrow/configuration.sh
COPY addon/gosungrow/assets /opt/gosungrow/assets

RUN chmod a+x /run.sh

WORKDIR /data
CMD ["/run.sh"]
