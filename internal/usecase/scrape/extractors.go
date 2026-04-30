package scrape

import (
	"strconv"
	"strings"

	"datamining-test/internal/domain"
)

func extractStores(body any) []domain.Store {
	var stores []domain.Store
	walk(body, func(m map[string]any) {
		id := textFrom(m, "id", "storeId", "store_id")
		name := textFrom(m, "name", "title")
		address := textFrom(m, "address", "street")
		city := textFrom(m, "city")
		if id == "" || (name == "" && address == "") {
			return
		}
		stores = append(stores, domain.Store{ID: id, Name: name, Address: address, City: city})
	})
	return stores
}

func extractProductsByCategory(body any, categories []string, limit int) []domain.Product {
	categorySet := make([]string, 0, len(categories))
	for _, c := range categories {
		if s := strings.ToLower(strings.TrimSpace(c)); s != "" {
			categorySet = append(categorySet, s)
		}
	}
	countByCategory := make(map[string]int)
	var out []domain.Product
	walk(body, func(m map[string]any) {
		name := textFrom(m, "name", "title", "productName")
		if name == "" {
			return
		}
		price, ok := numberFrom(m, "price", "currentPrice", "regularPrice", "discountPrice", "value")
		if !ok || price <= 0 {
			return
		}
		link := textFrom(m, "url", "link", "seoUrl")
		if link != "" && strings.HasPrefix(link, "/") {
			link = baseURL + link
		}
		rawCategory := strings.ToLower(textFrom(m, "category", "categoryName", "section", "group"))
		if rawCategory == "" {
			rawCategory = "unknown"
		}
		fullBlob := strings.ToLower(name + " " + rawCategory)
		matched := ""
		for _, c := range categorySet {
			if strings.Contains(fullBlob, c) {
				matched = c
				break
			}
		}
		if matched == "" || countByCategory[matched] >= limit {
			return
		}
		out = append(out, domain.Product{
			Name:     strings.TrimSpace(name),
			Price:    price,
			URL:      link,
			Category: matched,
		})
		countByCategory[matched]++
	})
	return out
}

func walk(node any, onObject func(map[string]any)) {
	switch t := node.(type) {
	case map[string]any:
		onObject(t)
		for _, v := range t {
			walk(v, onObject)
		}
	case []any:
		for _, v := range t {
			walk(v, onObject)
		}
	}
}

func textFrom(m map[string]any, keys ...string) string {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case string:
			if strings.TrimSpace(x) != "" {
				return x
			}
		case float64:
			return strconv.FormatFloat(x, 'f', -1, 64)
		}
	}
	return ""
}

func numberFrom(m map[string]any, keys ...string) (float64, bool) {
	for _, k := range keys {
		v, ok := m[k]
		if !ok || v == nil {
			continue
		}
		switch x := v.(type) {
		case float64:
			return x, true
		case string:
			x = strings.ReplaceAll(x, ",", ".")
			n, err := strconv.ParseFloat(x, 64)
			if err == nil {
				return n, true
			}
		}
	}
	return 0, false
}
