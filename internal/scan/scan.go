package scan

import (
	"context"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/fecailabs/imprint/internal/fetch"
	"github.com/fecailabs/imprint/internal/fingerprint"
)

type Result struct {
	Target       string              `json:"target"`
	URL          string              `json:"url,omitempty"`
	Status       int                 `json:"status,omitempty"`
	Title        string              `json:"title,omitempty"`
	IP           string              `json:"ip,omitempty"`
	Server       string              `json:"server,omitempty"`
	Technologies []fingerprint.Match `json:"technologies"`
	Error        string              `json:"error,omitempty"`
}

type Options struct {
	Concurrency int
	Timeout     time.Duration
	Retries     int
	Insecure    bool
	Paths       []string
	Crawl       bool
}

var titlePattern = regexp.MustCompile(`(?is)<title[^>]*>(.*?)</title>`)

func extractTitle(body []byte) string {
	match := titlePattern.FindSubmatch(body)
	if match == nil {
		return ""
	}
	title := strings.TrimSpace(string(match[1]))
	title = strings.Join(strings.Fields(title), " ")
	return title
}

func Run(ctx context.Context, targets []string, engine *fingerprint.Engine, options Options) []Result {
	client := fetch.New(options.Timeout, options.Insecure, options.Retries)
	concurrency := options.Concurrency
	if concurrency < 1 {
		concurrency = 1
	}

	results := make([]Result, len(targets))
	semaphore := make(chan struct{}, concurrency)
	var waitGroup sync.WaitGroup

	for index, target := range targets {
		waitGroup.Add(1)
		semaphore <- struct{}{}
		go func(position int, host string) {
			defer waitGroup.Done()
			defer func() { <-semaphore }()
			result := Result{Target: host, Technologies: []fingerprint.Match{}}
			response, err := client.Get(ctx, host)
			if err != nil {
				result.Error = err.Error()
				results[position] = result
				return
			}
			result.URL = response.URL
			result.Status = response.Status
			result.IP = response.IP
			result.Server = response.Server
			result.Title = extractTitle(response.Body)
			result.Technologies = engine.Analyze(response)
			if len(options.Paths) > 0 || options.Crawl {
				seen := make(map[string]bool)
				for _, match := range result.Technologies {
					seen[match.Name] = true
				}
				merge := func(extra *fetch.Response) {
					for _, match := range engine.Analyze(extra) {
						if !seen[match.Name] {
							seen[match.Name] = true
							result.Technologies = append(result.Technologies, match)
						}
					}
				}
				base := strings.TrimRight(response.URL, "/")
				for _, path := range options.Paths {
					if extra, pathErr := client.GetURL(ctx, base+path); pathErr == nil {
						merge(extra)
					}
				}
				if options.Crawl {
					for _, link := range extractLinks(response.Body, response.URL, crawlLimit) {
						if extra, linkErr := client.GetURL(ctx, link); linkErr == nil {
							merge(extra)
						}
					}
				}
			}
			results[position] = result
		}(index, target)
	}

	waitGroup.Wait()
	return results
}
