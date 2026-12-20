FROM --platform=$BUILDPLATFORM alpine:latest AS core
ARG TARGETARCH
COPY scripts/xray.sh /
RUN /xray.sh "$TARGETARCH" /out

FROM --platform=$BUILDPLATFORM golang:1.26.12-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=$TARGETARCH GOARM=7 go build -trimpath -buildvcs=false -ldflags="-s -w -X main.version=$VERSION" -o /gateway . && mkdir /data

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/matsurify-vpn/matsurify-gateway"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build --chown=65532:65532 /data /data
COPY --from=build /gateway /usr/bin/matsurify-gateway
COPY --from=core /out/xray /usr/bin/xray
COPY --from=core /out/LICENSE.xray /licenses/
COPY scripts/matsurify.sh /usr/local/bin/matsurify
COPY LICENSE NOTICE /licenses/
COPY licenses/ /licenses/deps/
ENV PRINT_ACCESS=false DATA_DIR=/data XRAY_BIN=/usr/bin/xray WEB_BIND=0.0.0.0 PROXY_BIND=0.0.0.0
USER 65532:65532
EXPOSE 9090 8080 1080
ENTRYPOINT ["/usr/bin/matsurify-gateway"]
