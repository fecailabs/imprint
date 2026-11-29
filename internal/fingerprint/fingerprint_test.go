package fingerprint

import (
	"net/http"
	"testing"

	"github.com/fecailabs/imprint/internal/fetch"
	"github.com/fecailabs/imprint/internal/techdb"
)

func engine(t *testing.T) *Engine {
	t.Helper()
	catalog, err := techdb.Load()
	if err != nil {
		t.Fatalf("load catalog: %v", err)
	}
	return NewEngine(catalog)
}

func find(matches []Match, name string) (Match, bool) {
	for _, match := range matches {
		if match.Name == name {
			return match, true
		}
	}
	return Match{}, false
}

func TestHeaderVersionExtraction(t *testing.T) {
	response := &fetch.Response{
		Headers: http.Header{"Server": []string{"nginx/1.25.3"}},
	}
	matches := engine(t).Analyze(response)
	match, ok := find(matches, "Nginx")
	if !ok {
		t.Fatalf("expected Nginx, got %+v", matches)
	}
	if match.Version != "1.25.3" {
		t.Fatalf("expected version 1.25.3, got %q", match.Version)
	}
}

func TestImpliesChain(t *testing.T) {
	response := &fetch.Response{
		Headers: http.Header{"X-Powered-By": []string{"Next.js"}},
	}
	matches := engine(t).Analyze(response)
	for _, want := range []string{"Next.js", "React", "Node.js"} {
		if _, ok := find(matches, want); !ok {
			t.Fatalf("expected %s in %+v", want, matches)
		}
	}
}

func TestHTMLAndImpliedStack(t *testing.T) {
	response := &fetch.Response{
		Body: []byte(`<html><head><meta name="generator" content="WordPress 6.4"></head><body><link href="/wp-content/themes/x/style.css"></body></html>`),
	}
	matches := engine(t).Analyze(response)
	wp, ok := find(matches, "WordPress")
	if !ok {
		t.Fatalf("expected WordPress, got %+v", matches)
	}
	if wp.Version != "6.4" {
		t.Fatalf("expected WordPress 6.4, got %q", wp.Version)
	}
	for _, want := range []string{"PHP", "MySQL"} {
		if _, ok := find(matches, want); !ok {
			t.Fatalf("expected implied %s in %+v", want, matches)
		}
	}
}

func TestNoFalsePositiveOnBareResponse(t *testing.T) {
	response := &fetch.Response{
		Headers: http.Header{"Content-Type": []string{"text/html"}},
		Body:    []byte(`<html><head><title>hello</title></head><body>plain</body></html>`),
	}
	matches := engine(t).Analyze(response)
	if len(matches) != 0 {
		t.Fatalf("expected no detections, got %+v", matches)
	}
}
