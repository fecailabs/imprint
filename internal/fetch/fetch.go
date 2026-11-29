package fetch

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"strings"
	"time"
)

const userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

const maxBodyBytes = 1 << 20

type Response struct {
	URL     string
	Status  int
	Headers http.Header
	Cookies []*http.Cookie
	Body    []byte
	TLS     bool
	IP      string
	Server  string
}

type Client struct {
	http    *http.Client
	timeout time.Duration
	retries int
}

func New(timeout time.Duration, insecure bool, retries int) *Client {
	transport := &http.Transport{
		TLSClientConfig:     &tls.Config{InsecureSkipVerify: insecure},
		MaxIdleConnsPerHost: 8,
		DisableKeepAlives:   false,
		ForceAttemptHTTP2:   true,
	}
	if retries < 0 {
		retries = 0
	}
	return &Client{
		http: &http.Client{
			Transport: transport,
			Timeout:   timeout,
		},
		timeout: timeout,
		retries: retries,
	}
}

func normalize(target string) []string {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil
	}
	if strings.HasPrefix(target, "http://") || strings.HasPrefix(target, "https://") {
		return []string{target}
	}
	return []string{"https://" + target, "http://" + target}
}

func (c *Client) fetchOne(ctx context.Context, url string) (*Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", userAgent)
	request.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	var remote string
	trace := &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) {
			if info.Conn != nil {
				if host, _, splitErr := net.SplitHostPort(info.Conn.RemoteAddr().String()); splitErr == nil {
					remote = host
				}
			}
		},
	}
	request = request.WithContext(httptrace.WithClientTrace(request.Context(), trace))

	response, err := c.http.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxBodyBytes))
	if err != nil {
		return nil, err
	}

	return &Response{
		URL:     response.Request.URL.String(),
		Status:  response.StatusCode,
		Headers: response.Header,
		Cookies: response.Cookies(),
		Body:    body,
		TLS:     response.TLS != nil,
		IP:      remote,
		Server:  response.Header.Get("Server"),
	}, nil
}

func (c *Client) Get(ctx context.Context, target string) (*Response, error) {
	var lastErr error
	for _, url := range normalize(target) {
		if response, err := c.GetURL(ctx, url); err == nil {
			return response, nil
		} else {
			lastErr = err
		}
	}
	return nil, lastErr
}

func (c *Client) GetURL(ctx context.Context, url string) (*Response, error) {
	var lastErr error
	for attempt := 0; attempt <= c.retries; attempt++ {
		timed, cancel := context.WithTimeout(ctx, c.timeout)
		response, err := c.fetchOne(timed, url)
		cancel()
		if err == nil {
			return response, nil
		}
		lastErr = err
	}
	return nil, lastErr
}
