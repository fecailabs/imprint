package scan

import "testing"

func TestExtractLinks(t *testing.T) {
	body := []byte(`<a href="/admin">a</a><script src="https://cdn.other.com/x.js"></script><a href='about.html'>b</a>`)
	links := extractLinks(body, "https://site.test/app/index.html", 10)
	want := map[string]bool{
		"https://site.test/admin":          true,
		"https://site.test/app/about.html": true,
	}
	for _, link := range links {
		if !want[link] {
			t.Fatalf("unexpected link: %s (got %v)", link, links)
		}
		delete(want, link)
	}
	if len(want) != 0 {
		t.Fatalf("missing links: %v", want)
	}
	for _, link := range links {
		if link == "https://cdn.other.com/x.js" {
			t.Fatal("cross-origin link should be excluded")
		}
	}
}

func TestExtractLinksLimit(t *testing.T) {
	body := []byte(`<a href="/a">1</a><a href="/b">2</a><a href="/c">3</a>`)
	if got := extractLinks(body, "https://site.test/", 2); len(got) != 2 {
		t.Fatalf("expected limit of 2, got %d", len(got))
	}
}
