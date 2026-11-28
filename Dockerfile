FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gtmfind ./cmd/gtmfind

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/jaizendra-netizen/gtm-tool-finder-container" \
      org.opencontainers.image.url="https://www.onegtmlab.dev/tool-directory" \
      org.opencontainers.image.licenses="MIT"
COPY --from=build /gtmfind /gtmfind
ENTRYPOINT ["/gtmfind"]
