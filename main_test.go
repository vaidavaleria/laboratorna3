package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lab2_variant14_gold/analyzer"
)

func TestRunAnalyzeOfflineAndEscapeReport(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "dataset.json")
	report := filepath.Join(dir, "report.html")
	seed := int64(42)
	dataset := newDataset(`<b>Тест</b> & "дані"`, []float64{100, 200, 300, 400, 500}, time.Date(2026, 12, 17, 13, 10, 8, 0, time.FixedZone("UTC+2", 2*60*60)), &seed)
	data, err := marshalDataset(dataset)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, data, 0644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := runAnalyze([]string{"--mode", "offline", "--input", input, "--report", report}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("code=%d, stderr=%s", code, stderr.String())
	}
	html, err := os.ReadFile(report)
	if err != nil {
		t.Fatal(err)
	}
	text := string(html)
	if strings.Contains(text, `<b>Тест</b>`) || !strings.Contains(text, "&lt;b&gt;Тест&lt;/b&gt;") {
		t.Fatalf("subject не був екранований: %s", text)
	}
	if strings.Contains(text, "<script") {
		t.Fatalf("report містить незахищений script-тег")
	}
}

func TestReadDatasetRejectsSecondDocumentAndUnknownField(t *testing.T) {
	for _, content := range []string{
		`{"schemaVersion":1} {"schemaVersion":1}`,
		`{"schemaVersion":1,"variantId":14,"subject":"2025","values":[100,200,300,400,500],"unit":"PLN","origin":"generator","obtainedAt":"2026-12-17T13:10:08Z","extra":true}`,
		``,
	} {
		path := filepath.Join(t.TempDir(), "dataset.json")
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := readDataset(path); err == nil {
			t.Fatalf("очікувалась помилка для: %q", content)
		}
	}
}

func TestExistingOutputIsNotReplaced(t *testing.T) {
	dir := t.TempDir()
	save := filepath.Join(dir, "dataset.json")
	if err := os.WriteFile(save, []byte("OLD"), 0644); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	code := runAnalyze([]string{"--mode", "online", "--count", "5", "--subject", "2025", "--save", save}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("очікувався code 1, отримано %d", code)
	}
	data, err := os.ReadFile(save)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "OLD" {
		t.Fatalf("наявний файл змінено: %q", data)
	}
}

func TestRunAnalyzeRejectsInvalidAnalysisYear(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := runAnalyze([]string{"--mode", "online", "--count", "5", "--subject", "1899", "--seed", "42"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("очікувався code 2, отримано %d; stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "--subject") {
		t.Fatalf("очікуване повідомлення про некоректний --subject, отримано: %s", stderr.String())
	}
}

func TestRenderReportHasNoRepeatsAndZeroCategory(t *testing.T) {
	dataset := newDataset("2025", []float64{110, 220, 330, 440, 550}, time.Date(2026, 12, 17, 13, 0, 0, 0, time.UTC), nil)
	series, err := analyzer.NewGoldPriceSeries(dataset.Subject, dataset.Values)
	if err != nil {
		t.Fatal(err)
	}
	stats, _ := series.CalculateStatistics()
	categories, _ := series.CalculateCategories()
	result := analyzer.AnalysisResult{
		Subject: dataset.Subject, Prices: dataset.Values, Statistics: stats,
		Categories: categories, Repeats: series.CalculateRepeats(),
	}
	html, err := renderReport(dataset, result, "offline", time.Date(2026, 12, 17, 14, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	text := string(html)
	if !strings.Contains(text, "Повторів немає.") {
		t.Fatal("очікуване повідомлення про відсутність повторів")
	}
	if !strings.Contains(text, "Низька") || !strings.Contains(text, "Пікова") {
		t.Fatal("не показані всі предметні категорії")
	}
}
