package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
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

func TestRunRepackUsesRequestedIndent(t *testing.T) {
	for _, indent := range []int{0, 2, 4} {
		t.Run(strconv.Itoa(indent), func(t *testing.T) {
			dir := t.TempDir()
			input := filepath.Join(dir, "dataset.json")
			output := filepath.Join(dir, "formatted.json")
			dataset := newDataset("2025", []float64{100, 200, 300, 400, 500}, time.Date(2026, 12, 18, 19, 0, 0, 0, time.UTC), nil)
			data, err := marshalDataset(dataset)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(input, data, 0644); err != nil {
				t.Fatal(err)
			}

			var stdout, stderr bytes.Buffer
			code := runRepack([]string{"--input", input, "--output", output, "--indent", strconv.Itoa(indent)}, &stdout, &stderr)
			if code != 0 {
				t.Fatalf("code=%d, stderr=%s", code, stderr.String())
			}
			formatted, err := os.ReadFile(output)
			if err != nil {
				t.Fatal(err)
			}
			if formatted[len(formatted)-1] != '\n' {
				t.Fatal("вихідний JSON має завершуватися символом нового рядка")
			}
			if indent == 0 {
				if strings.Contains(string(formatted[:len(formatted)-1]), "\n") {
					t.Fatal("компактний JSON містить внутрішні переноси рядків")
				}
			} else if !strings.Contains(string(formatted), "\n"+strings.Repeat(" ", indent)+`"schemaVersion"`) {
				t.Fatalf("JSON не має очікуваного відступу %d пробіли(ів): %s", indent, formatted)
			}
			got, err := readDataset(output)
			if err != nil {
				t.Fatalf("переформатований набір не проходить перевірку: %v", err)
			}
			if got.Subject != dataset.Subject || !reflect.DeepEqual(got.Values, dataset.Values) {
				t.Fatalf("вихідний набір змінився: отримано %#v, очікувалося %#v", got, dataset)
			}
		})
	}
}

func TestRunRepackRequiresAllFlagsAndSupportedIndent(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "dataset.json")
	output := filepath.Join(dir, "formatted.json")
	tests := []struct {
		name string
		args []string
	}{
		{name: "missing input", args: []string{"--output", output, "--indent", "2"}},
		{name: "missing output", args: []string{"--input", input, "--indent", "2"}},
		{name: "missing indent", args: []string{"--input", input, "--output", output}},
		{name: "unsupported indent 1", args: []string{"--input", input, "--output", output, "--indent", "1"}},
		{name: "unsupported indent 3", args: []string{"--input", input, "--output", output, "--indent", "3"}},
		{name: "negative indent", args: []string{"--input", input, "--output", output, "--indent", "-2"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if code := runRepack(tt.args, &stdout, &stderr); code != 2 {
				t.Fatalf("очікувався code 2, отримано %d; stderr=%s", code, stderr.String())
			}
		})
	}
}

func TestRunRepackRejectsInvalidInput(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "invalid.json")
	output := filepath.Join(dir, "formatted.json")
	if err := os.WriteFile(input, []byte(`{"schemaVersion":1,"unknown":true}`), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := runRepack([]string{"--input", input, "--output", output, "--indent", "2"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("очікувався code 1, отримано %d; stderr=%s", code, stderr.String())
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatalf("вихідний файл не має створюватися для некоректного набору; stat error = %v", err)
	}
}

func TestRunRepackDoesNotReplaceExistingOutput(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "dataset.json")
	output := filepath.Join(dir, "formatted.json")
	dataset := newDataset("2025", []float64{100, 200, 300, 400, 500}, time.Date(2026, 12, 18, 19, 0, 0, 0, time.UTC), nil)
	data, err := marshalDataset(dataset)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(input, data, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(output, []byte("KEEP"), 0644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	code := runRepack([]string{"--input", input, "--output", output, "--indent", "0"}, &stdout, &stderr)
	if code != 1 {
		t.Fatalf("очікувався code 1, отримано %d; stderr=%s", code, stderr.String())
	}
	got, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "KEEP" {
		t.Fatalf("наявний файл було змінено: %q", got)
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
