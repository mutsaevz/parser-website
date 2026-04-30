package app

import (
	"errors"
	"log"

	"datamining-test/internal/config"
	httpdelivery "datamining-test/internal/delivery/http"
	"datamining-test/internal/infra/exporter"
	"datamining-test/internal/infra/httpclient"
	"datamining-test/internal/usecase/scrape"
)

type Runtime struct {
	scrapeService *scrape.Service
	httpClient    *httpclient.ResilientClient
}

func Run(cfg config.Config) error {
	proxies, err := httpclient.LoadProxies(cfg.Proxy, cfg.ProxyListPath)
	if err != nil {
		return err
	}
	client, err := httpclient.New(proxies, cfg.Timeout, cfg.MaxRetries, cfg.RetryBaseDelay)
	if err != nil {
		return err
	}
	r := &Runtime{
		scrapeService: scrape.New(client),
		httpClient:    client,
	}

	if cfg.HealthcheckOnly {
		ok, err := client.Healthcheck()
		if err != nil {
			return err
		}
		log.Printf("proxy healthcheck done, alive=%d/%d", ok, client.ProxyCount())
		return nil
	}
	if cfg.Serve {
		log.Printf("service started on %s", cfg.ListenAddr)
		return httpdelivery.RunServer(cfg, client, r)
	}
	return r.RunOnce(cfg)
}

func (r *Runtime) RunOnce(cfg config.Config) error {
	store, err := r.scrapeService.ResolveStore(cfg.City)
	if err != nil {
		return err
	}
	log.Printf("selected store: %s (%s), id=%s", store.Name, store.Address, store.ID)

	products, err := r.scrapeService.CollectByCategories(store.ID, cfg.Categories, cfg.Limit)
	if err != nil {
		return err
	}
	if len(products) == 0 {
		return errors.New("no products found for selected categories")
	}
	if err := exporter.Write(cfg.OutPath, cfg.Format, products); err != nil {
		return err
	}
	log.Printf("saved %d products to %s (format=%s)", len(products), cfg.OutPath, cfg.Format)
	return nil
}
