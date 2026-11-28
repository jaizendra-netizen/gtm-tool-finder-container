// Package finder is a tiny client for the free, read-only GTM Tool Finder API
// that serves the public OneGTMLab tool directory (https://www.onegtmlab.dev/tool-directory).
package finder

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// BaseURL is the public API. No key and no sign-up.
const BaseURL = "https://gtm-tool-finder-api.jaizendra.workers.dev"

// Entry is one directory entry: a tool, a category, a comparison or a glossary term.
type Entry struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Kind        string  `json:"kind"`
	Category    *string `json:"category"`
	URL         string  `json:"url"`
	Description string  `json:"description"`
}

// Page is one page of search results.
type Page struct {
	Total  int     `json:"total"`
	Limit  int     `json:"limit"`
	Offset int     `json:"offset"`
	Data   []Entry `json:"data"`
}

// SearchURL builds the request URL for a search. kind may be "", "tool", "category", "comparison" or "glossary".
func SearchURL(base, q, kind string, limit int) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if kind != "" {
		v.Set("kind", kind)
	}
	if limit > 0 {
		v.Set("limit", fmt.Sprint(limit))
	}
	return strings.TrimRight(base, "/") + "/tools?" + v.Encode()
}

// ParsePage decodes an API response body.
func ParsePage(b []byte) (Page, error) {
	var p Page
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("decode: %w", err)
	}
	return p, nil
}

// Render formats a page as plain text, one entry per block.
func Render(p Page) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d match(es), showing %d\n", p.Total, len(p.Data))
	for _, e := range p.Data {
		fmt.Fprintf(&sb, "\n[%s] %s\n  %s\n  %s\n", e.Kind, e.Name, e.URL, e.Description)
	}
	return sb.String()
}

// Search calls the API.
func Search(base, q, kind string, limit int) (Page, error) {
	c := http.Client{Timeout: 20 * time.Second}
	resp, err := c.Get(SearchURL(base, q, kind, limit))
	if err != nil {
		return Page{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return Page{}, fmt.Errorf("api answered HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return Page{}, err
	}
	return ParsePage(b)
}
