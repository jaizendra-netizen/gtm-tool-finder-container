package finder

import (
	"strings"
	"testing"
)

func TestSearchURL(t *testing.T) {
	got := SearchURL("https://x.test/", "clay crm", "tool", 5)
	for _, want := range []string{"https://x.test/tools?", "q=clay+crm", "kind=tool", "limit=5"} {
		if !strings.Contains(got, want) {
			t.Fatalf("%q missing %q", got, want)
		}
	}
}

func TestParseAndRender(t *testing.T) {
	body := []byte(`{"total":1,"limit":1,"offset":0,"data":[{"id":"clay","name":"Clay","kind":"tool","category":"data-platforms","url":"https://www.onegtmlab.dev/tool-directory/data-platforms/clay","description":"GTM orchestration spreadsheet"}]}`)
	p, err := ParsePage(body)
	if err != nil || len(p.Data) != 1 {
		t.Fatalf("parse: %v %+v", err, p)
	}
	out := Render(p)
	if !strings.Contains(out, "[tool] Clay") || !strings.Contains(out, "onegtmlab.dev/tool-directory") {
		t.Fatalf("render: %s", out)
	}
}

func TestParseBad(t *testing.T) {
	if _, err := ParsePage([]byte("nope")); err == nil {
		t.Fatal("expected error")
	}
}
