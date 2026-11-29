// Package crawler is a small concurrent web crawler. It stays on the host it
// started from, fetches pages with a bounded number of workers, and records
// each page's <title> and the links it found.
package crawler

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// Result describes one crawled page.
type Result struct {
	URL   string
	Title string
	Links []string
	Err   error
}

// Crawler fetches pages concurrently while staying on one host.
type Crawler struct {
	Client    *http.Client
	Workers   int
	MaxPages  int
	UserAgent string
}

// New returns a Crawler with sensible defaults.
func New() *Crawler {
	return &Crawler{
		Client:    &http.Client{Timeout: 10 * time.Second},
		Workers:   4,
		MaxPages:  50,
		UserAgent: "go-web-crawler (practice project)",
	}
}

// Crawl starts at start and returns every visited page keyed by URL.
func (c *Crawler) Crawl(start string) map[string]*Result {
	startURL, err := url.Parse(start)
	if err != nil {
		return map[string]*Result{start: {URL: start, Err: err}}
	}
	host := startURL.Host

	type job struct{ u string }
	jobs := make(chan job)
	var wg sync.WaitGroup
	var mu sync.Mutex
	results := map[string]*Result{}
	queued := map[string]bool{start: true}
	remaining := c.MaxPages - 1 // the start page counts toward the limit

	worker := func() {
		for j := range jobs {
			res := c.fetch(j.u)
			mu.Lock()
			results[j.u] = res
			for _, link := range res.Links {
				if remaining <= 0 {
					break
				}
				if u, err := url.Parse(link); err == nil && u.Host == host && !queued[link] {
					queued[link] = true
					remaining--
					wg.Add(1)
					go func(u string) { jobs <- job{u} }(link)
				}
			}
			mu.Unlock()
			wg.Done()
		}
	}

	n := c.Workers
	if n < 1 {
		n = 1
	}
	for i := 0; i < n; i++ {
		go worker()
	}
	wg.Add(1)
	go func() { jobs <- job{start} }()
	wg.Wait()
	// All work finished; safe to close now that no sender can remain.
	close(jobs)
	return results
}

func (c *Crawler) fetch(u string) *Result {
	res := &Result{URL: u}
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		res.Err = err
		return res
	}
	req.Header.Set("User-Agent", c.UserAgent)
	resp, err := c.Client.Do(req)
	if err != nil {
		res.Err = err
		return res
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		res.Err = fmt.Errorf("status %d", resp.StatusCode)
		return res
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		res.Err = err
		return res
	}
	res.Title = extractTitle(string(body))
	res.Links = resolveLinks(u, extractHrefs(string(body)))
	return res
}

func extractTitle(html string) string {
	lower := strings.ToLower(html)
	open := strings.Index(lower, "<title>")
	if open == -1 {
		return ""
	}
	closeTag := strings.Index(lower[open:], "</title>")
	if closeTag == -1 {
		return ""
	}
	return strings.TrimSpace(html[open+7 : open+closeTag])
}

func extractHrefs(html string) []string {
	var out []string
	lower := strings.ToLower(html)
	for i := 0; i < len(lower); {
		idx := strings.Index(lower[i:], `href="`)
		if idx == -1 {
			break
		}
		start := i + idx + 6
		end := strings.Index(html[start:], `"`)
		if end == -1 {
			break
		}
		out = append(out, html[start:start+end])
		i = start + end + 1
	}
	return out
}

func resolveLinks(base string, hrefs []string) []string {
	baseURL, err := url.Parse(base)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var out []string
	for _, h := range hrefs {
		ref, err := url.Parse(h)
		if err != nil {
			continue
		}
		abs := baseURL.ResolveReference(ref)
		abs.Fragment = ""
		if (abs.Scheme == "http" || abs.Scheme == "https") && !seen[abs.String()] {
			seen[abs.String()] = true
			out = append(out, abs.String())
		}
	}
	return out
}
