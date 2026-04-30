package config

import (
	"errors"
	"flag"
	"strings"
	"time"
)

type Config struct {
	Proxy           string
	ProxyListPath   string
	City            string
	Categories      []string
	Limit           int
	OutPath         string
	Format          string
	Timeout         time.Duration
	MaxRetries      int
	RetryBaseDelay  time.Duration
	HealthcheckOnly bool
	Serve           bool
	ListenAddr      string
}

func ParseFlags(args []string) (Config, error) {
	fs := flag.NewFlagSet("parser", flag.ContinueOnError)

	proxyAddr := fs.String("proxy", "", "single proxy URL, e.g. http://user:pass@host:port")
	proxyList := fs.String("proxy-list", "", "file path with proxies (1 per line), preferred for production")
	city := fs.String("city", "Москва", "delivery city/address hint to select store")
	categoriesRaw := fs.String("categories", "молоко,хлеб", "comma separated categories")
	limit := fs.Int("limit", 30, "max products per category")
	outPath := fs.String("out", "output/products.json", "output file path")
	format := fs.String("format", "json", "output format: json, csv, or all")
	timeoutSeconds := fs.Int("timeout-sec", 30, "HTTP timeout per request, seconds")
	maxRetries := fs.Int("max-retries", 4, "retries per request (with proxy rotation)")
	retryBaseMs := fs.Int("retry-base-ms", 800, "base retry delay in ms (exponential backoff)")
	healthcheckOnly := fs.Bool("healthcheck-only", false, "check proxy pool and exit")
	serve := fs.Bool("serve", false, "run as HTTP service")
	listenAddr := fs.String("listen", ":8080", "HTTP listen address for service mode")

	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}

	cfg := Config{
		Proxy:           strings.TrimSpace(*proxyAddr),
		ProxyListPath:   strings.TrimSpace(*proxyList),
		City:            strings.TrimSpace(*city),
		Categories:      splitCSV(*categoriesRaw),
		Limit:           *limit,
		OutPath:         strings.TrimSpace(*outPath),
		Format:          strings.ToLower(strings.TrimSpace(*format)),
		Timeout:         time.Duration(*timeoutSeconds) * time.Second,
		MaxRetries:      *maxRetries,
		RetryBaseDelay:  time.Duration(*retryBaseMs) * time.Millisecond,
		HealthcheckOnly: *healthcheckOnly,
		Serve:           *serve,
		ListenAddr:      strings.TrimSpace(*listenAddr),
	}
	return cfg, validate(cfg)
}

func validate(cfg Config) error {
	if len(cfg.Categories) == 0 {
		return errors.New("at least one category must be provided")
	}
	if cfg.Limit <= 0 {
		return errors.New("limit must be > 0")
	}
	if cfg.Proxy == "" && cfg.ProxyListPath == "" {
		return errors.New("proxy is required: pass -proxy or -proxy-list")
	}
	if cfg.Timeout <= 0 {
		return errors.New("timeout-sec must be > 0")
	}
	if cfg.MaxRetries < 0 {
		return errors.New("max-retries cannot be negative")
	}
	if cfg.RetryBaseDelay < 0 {
		return errors.New("retry-base-ms cannot be negative")
	}
	if cfg.City == "" {
		return errors.New("city must be non-empty")
	}
	if cfg.Serve && cfg.ListenAddr == "" {
		return errors.New("listen address must be non-empty in serve mode")
	}
	return nil
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
