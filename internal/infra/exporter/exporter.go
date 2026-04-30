package exporter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"datamining-test/internal/domain"
)

func Write(outPath, format string, products []domain.Product) error {
	if err := os.MkdirAll(filepath.Dir(outPath), 0o755); err != nil {
		return err
	}
	switch format {
	case "json":
		return writeJSON(outPath, products)
	case "csv":
		return writeCSV(outPath, products)
	case "all":
		if err := writeJSON(outPath, products); err != nil {
			return err
		}
		return writeCSV(csvPathFor(outPath), products)
	default:
		return fmt.Errorf("unsupported format: %s", format)
	}
}

func writeJSON(path string, products []domain.Product) error {
	b, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func writeCSV(path string, products []domain.Product) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"name", "price", "url", "category"}); err != nil {
		return err
	}
	for _, p := range products {
		row := []string{p.Name, strconv.FormatFloat(p.Price, 'f', 2, 64), p.URL, p.Category}
		if err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}

func csvPathFor(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".csv" {
		return path
	}
	if ext == ".json" {
		return strings.TrimSuffix(path, ext) + ".csv"
	}
	return path + ".csv"
}
