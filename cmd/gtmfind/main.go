// gtmfind searches the public GTM Tool Finder directory from the command line.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	_ "golang.org/x/crypto/x509roots/fallback" // CA roots so the binary works in an empty (scratch) container

	finder "github.com/jaizendra-netizen/gtm-tool-finder-container"
)

func main() {
	kind := flag.String("kind", "", "tool, category, comparison or glossary")
	limit := flag.Int("limit", 5, "number of results")
	flag.Parse()
	q := strings.Join(flag.Args(), " ")
	if q == "" {
		fmt.Fprintln(os.Stderr, "usage: gtmfind [-kind tool|category|comparison|glossary] [-limit N] <search words>")
		os.Exit(2)
	}
	p, err := finder.Search(finder.BaseURL, q, *kind, *limit)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(finder.Render(p))
}
