package main

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"time"

	"lab2_variant14_gold/analyzer"
)

//go:embed report-template.html
var reportFiles embed.FS

type ReportIndex struct {
	Position int
	Value    float64
}

type ReportData struct {
	Title       string
	VariantID   int
	VariantName string
	Subject     string
	Origin      string
	RunMode     string
	ObtainedAt  string
	GeneratedAt string
	Unit        string
	Values      []ReportIndex
	Statistics  analyzer.Statistics
	Categories  []analyzer.Category
	Repeats     []analyzer.Repeat
}

func renderReport(dataset Dataset, result analyzer.AnalysisResult, mode string, generatedAt time.Time) ([]byte, error) {
	templateText, err := reportFiles.ReadFile("report-template.html")
	if err != nil {
		return nil, fmt.Errorf("не вдалося прочитати шаблон HTML: %w", err)
	}
	tmpl, err := template.New("report").Parse(string(templateText))
	if err != nil {
		return nil, fmt.Errorf("пошкоджений шаблон HTML: %w", err)
	}

	values := make([]ReportIndex, len(result.Prices))
	for i, value := range result.Prices {
		values[i] = ReportIndex{Position: i + 1, Value: value}
	}
	data := ReportData{
		Title:       "Звіт про ціну грама золота",
		VariantID:   variantID,
		VariantName: "Ціна грама золота",
		Subject:     dataset.Subject,
		Origin:      dataset.Origin,
		RunMode:     mode,
		ObtainedAt:  dataset.ObtainedAt,
		GeneratedAt: generatedAt.Format(time.RFC3339),
		Unit:        dataset.Unit,
		Values:      values,
		Statistics:  result.Statistics,
		Categories:  result.Categories,
		Repeats:     result.Repeats,
	}
	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("не вдалося сформувати HTML-звіт: %w", err)
	}
	return output.Bytes(), nil
}
