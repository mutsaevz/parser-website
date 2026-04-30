package httpclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const storesURL = "https://lenta.com/api/v1/stores/"

type ResilientClient struct {
	proxies        []string
	timeout        time.Duration
	maxRetries     int
	baseRetryDelay time.Duration
	counter        atomic.Uint64
}

func LoadProxies(singleProxy, proxyListPath string) ([]string, error) {
	var proxies []string
	if singleProxy != "" {
		proxies = append(proxies, singleProxy)
	}
	if proxyListPath != "" {
		raw, err := os.ReadFile(proxyListPath)
		if err != nil {
			return nil, fmt.Errorf("read proxy list: %w", err)
		}
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			proxies = append(proxies, line)
		}
	}
	if len(proxies) == 0 {
		return nil, errors.New("proxy pool is empty")
	}

	normalized := make([]string, 0, len(proxies))
	for _, p := range proxies {
		u, err := url.Parse(p)
		if err != nil {
			return nil, fmt.Errorf("bad proxy %q: %w", p, err)
		}
		if u.Scheme == "" || u.Host == "" {
			return nil, fmt.Errorf("bad proxy %q: scheme/host missing", p)
		}
		normalized = append(normalized, u.String())
	}
	slices.Sort(normalized)
	normalized = slices.Compact(normalized)
	return normalized, nil
}

func New(proxies []string, timeout time.Duration, maxRetries int, baseRetryDelay time.Duration) (*ResilientClient, error) {
	if len(proxies) == 0 {
		return nil, errors.New("proxy pool is empty")
	}
	return &ResilientClient{
		proxies:        proxies,
		timeout:        timeout,
		maxRetries:     maxRetries,
		baseRetryDelay: baseRetryDelay,
	}, nil
}

func (c *ResilientClient) DoJSON(endpoint string, out any) error {
	var errs []string
	attempts := c.maxRetries + 1
	for attempt := 0; attempt < attempts; attempt++ {
		proxyAddr := c.nextProxy()
		err := c.doJSONWithProxy(endpoint, proxyAddr, out)
		if err == nil {
			return nil
		}
		errs = append(errs, fmt.Sprintf("attempt=%d proxy=%s err=%v", attempt+1, maskProxy(proxyAddr), err))
		if !isRetryableError(err) || attempt == attempts-1 {
			break
		}
		time.Sleep(c.retryDelay(attempt))
	}
	return fmt.Errorf("request failed: %s", strings.Join(errs, " | "))
}

func (c *ResilientClient) Healthcheck() (int, error) {
	var ok atomic.Int32
	var wg sync.WaitGroup
	errCh := make(chan error, len(c.proxies))

	for _, proxyAddr := range c.proxies {
		wg.Add(1)
		go func(proxyAddr string) {
			defer wg.Done()
			var payload any
			err := c.doJSONWithProxy(storesURL, proxyAddr, &payload)
			if err != nil {
				errCh <- fmt.Errorf("proxy %s failed: %w", maskProxy(proxyAddr), err)
				return
			}
			ok.Add(1)
		}(proxyAddr)
	}
	wg.Wait()
	close(errCh)
	if ok.Load() == 0 {
		first := <-errCh
		return 0, first
	}
	for err := range errCh {
		log.Printf("warn: %v", err)
	}
	return int(ok.Load()), nil
}

func (c *ResilientClient) ProxyCount() int {
	return len(c.proxies)
}

func (c *ResilientClient) doJSONWithProxy(endpoint, proxyAddr string, out any) error {
	proxyURL, err := url.Parse(proxyAddr)
	if err != nil {
		return err
	}
	client := &http.Client{
		Timeout: c.timeout,
		Transport: &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		},
	}
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", randomUserAgent())
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "ru-RU,ru;q=0.9,en;q=0.8")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return fmt.Errorf("status %d: %s", resp.StatusCode, strings.TrimSpace(string(b)))
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *ResilientClient) retryDelay(attempt int) time.Duration {
	if c.baseRetryDelay <= 0 {
		return 0
	}
	backoff := c.baseRetryDelay * time.Duration(1<<attempt)
	jitter := time.Duration(rand.Int63n(int64(c.baseRetryDelay / 2)))
	return backoff + jitter
}

func (c *ResilientClient) nextProxy() string {
	idx := c.counter.Add(1)
	return c.proxies[int(idx-1)%len(c.proxies)]
}

func isRetryableError(err error) bool {
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "tls handshake") ||
		strings.Contains(msg, "eof") {
		return true
	}
	if strings.Contains(msg, "status 401") ||
		strings.Contains(msg, "status 403") ||
		strings.Contains(msg, "status 429") ||
		strings.Contains(msg, "status 500") ||
		strings.Contains(msg, "status 502") ||
		strings.Contains(msg, "status 503") ||
		strings.Contains(msg, "status 504") {
		return true
	}
	return false
}

func randomUserAgent() string {
	agents := []string{
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 14_4) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/123.0.0.0 Safari/537.36",
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36",
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
	return agents[int(h.Sum32())%len(agents)]
}

func maskProxy(proxyAddr string) string {
	u, err := url.Parse(proxyAddr)
	if err != nil {
		return "invalid-proxy"
	}
	host := u.Hostname()
	if host == "" {
		return "unknown-host"
	}
	if len(host) > 4 {
		host = host[:2] + "***" + host[len(host)-2:]
	}
	port := u.Port()
	if port == "" {
		return fmt.Sprintf("%s://%s", u.Scheme, host)
	}
	return fmt.Sprintf("%s://%s:%s", u.Scheme, host, port)
}
