package scrape

import (
	"errors"
	"fmt"
	"strings"

	"datamining-test/internal/domain"
)

const baseURL = "https://lenta.com"

type JSONRequester interface {
	DoJSON(endpoint string, out any) error
}

type Service struct {
	client JSONRequester
}

func New(client JSONRequester) *Service {
	return &Service{client: client}
}

func (s *Service) ResolveStore(cityHint string) (domain.Store, error) {
	var payload map[string]any
	if err := s.client.DoJSON(baseURL+"/api/v1/stores/", &payload); err != nil {
		return domain.Store{}, fmt.Errorf("fetch stores: %w", err)
	}
	stores := extractStores(payload)
	if len(stores) == 0 {
		return domain.Store{}, errors.New("stores not found in response")
	}
	hint := strings.ToLower(strings.TrimSpace(cityHint))
	for _, st := range stores {
		blob := strings.ToLower(st.Name + " " + st.City + " " + st.Address)
		if strings.Contains(blob, hint) {
			return st, nil
		}
	}
	return stores[0], nil
}

func (s *Service) CollectByCategories(storeID string, categories []string, limit int) ([]domain.Product, error) {
	paths := []string{
		fmt.Sprintf("%s/api/v1/stores/%s/home", baseURL, storeID),
		fmt.Sprintf("%s/api/v1/stores/%s/mobilepromo?hideAlcohol=false&limit=200&offset=0&type=weekly", baseURL, storeID),
		fmt.Sprintf("%s/api/v1/stores/%s/crazypromotions", baseURL, storeID),
	}
	var all []domain.Product
	var endpointErrs []string
	for _, p := range paths {
		var body any
		if err := s.client.DoJSON(p, &body); err != nil {
			endpointErrs = append(endpointErrs, fmt.Sprintf("%s => %v", p, err))
			continue
		}
		all = append(all, extractProductsByCategory(body, categories, limit)...)
	}
	if len(all) == 0 && len(endpointErrs) > 0 {
		return nil, fmt.Errorf("all category endpoints failed: %s", strings.Join(endpointErrs, " | "))
	}

	uniq := make(map[string]domain.Product)
	for _, p := range all {
		k := strings.ToLower(strings.TrimSpace(p.Name)) + "|" + strings.ToLower(strings.TrimSpace(p.Category))
		if _, ok := uniq[k]; !ok {
			uniq[k] = p
		}
	}
	out := make([]domain.Product, 0, len(uniq))
	for _, p := range uniq {
		out = append(out, p)
	}
	return out, nil
}
