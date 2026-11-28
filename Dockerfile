FROM golang:1.22 AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /gtmfind ./cmd/gtmfind

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/jaizendra-netizen/gtm-tool-finder-container" \
      org.opencontainers.image.url="https://www.onegtmlab.dev/tool-directory" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.title="gtm-tool-finder" \
      org.opencontainers.image.vendor="OneGTMLab" \
      org.opencontainers.image.documentation="https://www.onegtmlab.dev/tool-directory" \
      org.opencontainers.image.description="Container image and Go client for the free OneGTMLab GTM Tool Finder API" \
      io.artifacthub.package.readme-url="https://raw.githubusercontent.com/jaizendra-netizen/gtm-tool-finder-container/main/README.md" \
      io.artifacthub.package.license="MIT"
COPY --from=build /gtmfind /gtmfind
ENTRYPOINT ["/gtmfind"]
