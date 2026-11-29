package crawler

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// site builds a small linked site: / -> /a, /b; /a -> /b; /b -> /.
func site() *httptest.Server {
	mux := http.NewServeMux()
	page := func(title string, links ...string) string {
		var b strings.Builder
		fmt.Fprintf(&b, "<html><head><title>%s</title></head><body>", title)
		for _, l := range links {
			fmt.Fprintf(&b, `<a href="%s">%s</a>`, l, l)
		}
		b.WriteString("</body></html>")
		return b.String()
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page("home", "/a", "/b", "https://other.example/x"))
	})
	mux.HandleFunc("/a", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page("page a", "/b"))
	})
	mux.HandleFunc("/b", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, page("page b", "/"))
	})
	mux.HandleFunc("/missing", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	return httptest.NewServer(mux)
}

func TestCrawlVisitsWholeSite(t *testing.T) {
	srv := site()
	defer srv.Close()
	c := New()
	results := c.Crawl(srv.URL + "/")
	if len(results) != 3 {
		t.Fatalf("expected 3 pages, got %d: %v", len(results), results)
	}
	for _, path := range []string{"/", "/a", "/b"} {
		if results[srv.URL+path] == nil {
			t.Errorf("missing %s", path)
		}
	}
	if got := results[srv.URL+"/a"].Title; got != "page a" {
		t.Errorf("title = %q", got)
	}
}

func TestCrawlStaysOnHost(t *testing.T) {
	srv := site()
	defer srv.Close()
	results := New().Crawl(srv.URL + "/")
	for u := range results {
		if strings.Contains(u, "other.example") {
			t.Errorf("left the starting host: %s", u)
		}
	}
}

func TestMaxPages(t *testing.T) {
	srv := site()
	defer srv.Close()
	c := New()
	c.MaxPages = 2
	if n := len(c.Crawl(srv.URL + "/")); n > 2 {
		t.Errorf("visited %d pages with MaxPages=2", n)
	}
}

func TestStatusErrorRecorded(t *testing.T) {
	srv := site()
	defer srv.Close()
	results := New().Crawl(srv.URL + "/missing")
	if results[srv.URL+"/missing"].Err == nil {
		t.Error("expected an error for the 404 page")
	}
}

func TestExtractTitle(t *testing.T) {
	if got := extractTitle("<html><title>  Hi There </title></html>"); got != "Hi There" {
		t.Errorf("got %q", got)
	}
	if got := extractTitle("<html>none</html>"); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestResolveLinks(t *testing.T) {
	links := resolveLinks("https://a.example/dir/page",
		[]string{"other", "/abs", "#frag", "mailto:x@y.z", "other"})
	want := []string{"https://a.example/dir/other", "https://a.example/abs",
		"https://a.example/dir/page"} // #frag resolves back to the page itself
	if len(links) != len(want) {
		t.Fatalf("got %v", links)
	}
	for i := range want {
		if links[i] != want[i] {
			t.Errorf("link %d = %s, want %s", i, links[i], want[i])
		}
	}
}
