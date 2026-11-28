# gtm-tool-finder-container

A small container image (and Go client) for the free, read-only
[GTM Tool Finder API](https://gtm-tool-finder-api.jaizendra.workers.dev), which serves the public
[OneGTMLab GTM tool directory](https://www.onegtmlab.dev/tool-directory): API reviews of sales and marketing tools,
head-to-head comparisons and plain-English glossary terms. No API key, no sign-up.

## Run

```bash
docker run --rm quay.io/onegtmlab/gtm-tool-finder:1.0.0 -kind tool -limit 3 email verification
docker run --rm quay.io/onegtmlab/gtm-tool-finder:1.0.0 -kind glossary waterfall enrichment
```

The image holds one static binary (`gtmfind`) and nothing else, built `FROM scratch`.

## Use as a Go package

```go
import finder "github.com/jaizendra-netizen/gtm-tool-finder-container"

page, _ := finder.Search(finder.BaseURL, "clay crm", "tool", 5)
fmt.Print(finder.Render(page))
```

## Build and test

```bash
go test ./...
docker build -t gtm-tool-finder .
```

The tests cover URL building and the response decoder and need no network.

## API

`GET /tools?q=&kind=&category=&limit=&offset=` (`kind` is `tool`, `category`, `comparison` or `glossary`),
`GET /tools/{id}`, `GET /categories`, `GET /openapi.json`.

Built by [OneGTMLab](https://www.onegtmlab.dev), a GTM engineering agency. MIT licensed.
