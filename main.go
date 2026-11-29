package main

import (
	"flag"
	"fmt"
	"sort"

	"github.com/Nesm-a/go-web-crawler/crawler"
)

func main() {
	maxPages := flag.Int("max", 20, "maximum pages to visit")
	workers := flag.Int("workers", 4, "concurrent fetchers")
	flag.Parse()
	if flag.NArg() != 1 {
		fmt.Println("usage: go-web-crawler [-max N] [-workers N] https://example.com")
		return
	}
	c := crawler.New()
	c.MaxPages = *maxPages
	c.Workers = *workers
	results := c.Crawl(flag.Arg(0))
	urls := make([]string, 0, len(results))
	for u := range results {
		urls = append(urls, u)
	}
	sort.Strings(urls)
	for _, u := range urls {
		r := results[u]
		if r.Err != nil {
			fmt.Printf("ERR  %s (%v)\n", u, r.Err)
			continue
		}
		fmt.Printf("OK   %s - %s (%d links)\n", u, r.Title, len(r.Links))
	}
	fmt.Printf("%d page(s) visited\n", len(results))
}
