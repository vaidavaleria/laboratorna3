package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"lab2_variant14_gold/analyzer"
)

const (
	schemaVersion = 1
	variantID     = 14
	maxJSONSize   = 1 << 20
)

type Dataset struct {
	SchemaVersion int       `json:"schemaVersion"`
	VariantID     int       `json:"variantId"`
	Subject       string    `json:"subject"`
	Values        []float64 `json:"values"`
	Unit          string    `json:"unit"`
	Origin        string    `json:"origin"`
	ObtainedAt    string    `json:"obtainedAt"`
	Seed          *int64    `json:"seed,omitempty"`
}

func newDataset(subject string, values []float64, obtainedAt time.Time, seed *int64) Dataset {
	return Dataset{
		SchemaVersion: schemaVersion,
		VariantID:     variantID,
		Subject:       subject,
		Values:        values,
		Unit:          "PLN",
		Origin:        "generator",
		ObtainedAt:    obtainedAt.Format(time.RFC3339),
		Seed:          seed,
	}
}

func marshalDataset(dataset Dataset) ([]byte, error) {
	return marshalDatasetWithIndent(dataset, 2)
}

func marshalDatasetWithIndent(dataset Dataset, indent int) ([]byte, error) {
	if indent != 0 && indent != 2 && indent != 4 {
		return nil, fmt.Errorf("відступ має бути 0, 2 або 4")
	}
	var data []byte
	var err error
	if indent == 0 {
		data, err = json.Marshal(dataset)
	} else {
		data, err = json.MarshalIndent(dataset, "", strings.Repeat(" ", indent))
	}
	if err != nil {
		return nil, fmt.Errorf("не вдалося сформувати JSON: %w", err)
	}
	data = append(data, '\n')
	return data, nil
}

func readDataset(path string) (Dataset, error) {
	file, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("не вдалося відкрити вхідний файл %q: %w", path, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return Dataset{}, fmt.Errorf("не вдалося прочитати інформацію про файл %q: %w", path, err)
	}
	if info.IsDir() {
		return Dataset{}, fmt.Errorf("шлях %q є каталогом, а очікувався файл", path)
	}

	data, err := io.ReadAll(io.LimitReader(file, maxJSONSize+1))
	if err != nil {
		return Dataset{}, fmt.Errorf("не вдалося прочитати файл %q: %w", path, err)
	}
	if len(data) > maxJSONSize {
		return Dataset{}, fmt.Errorf("розмір файла %q перевищує 1 MiB", path)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var dataset Dataset
	if err := decoder.Decode(&dataset); err != nil {
		return Dataset{}, fmt.Errorf("пошкоджений JSON у файлі %q: %w", path, err)
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		if err == nil {
			return Dataset{}, fmt.Errorf("у файлі %q має бути один JSON-документ", path)
		}
		return Dataset{}, fmt.Errorf("пошкоджений JSON у файлі %q після першого документа: %w", path, err)
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Dataset{}, fmt.Errorf("пошкоджений JSON у файлі %q: %w", path, err)
	}
	if seedJSON, exists := raw["seed"]; exists && bytes.Equal(bytes.TrimSpace(seedJSON), []byte("null")) {
		return Dataset{}, fmt.Errorf("поле seed не може бути null")
	}
	if err := validateDataset(dataset); err != nil {
		return Dataset{}, fmt.Errorf("некоректні дані у файлі %q: %w", path, err)
	}
	return dataset, nil
}

func validateDataset(dataset Dataset) error {
	if dataset.SchemaVersion != schemaVersion {
		return fmt.Errorf("непідтримувана версія схеми %d", dataset.SchemaVersion)
	}
	if dataset.VariantID != variantID {
		return fmt.Errorf("чужий ідентифікатор варіанта %d", dataset.VariantID)
	}
	if strings.TrimSpace(dataset.Subject) == "" {
		return fmt.Errorf("предметний параметр порожній")
	}
	if utf8.RuneCountInString(dataset.Subject) > 100 {
		return fmt.Errorf("предметний параметр занадто довгий")
	}
	if dataset.Unit != "PLN" {
		return fmt.Errorf("непідтримувані одиниці вимірювання %q", dataset.Unit)
	}
	if dataset.Origin != "generator" {
		return fmt.Errorf("непідтримуване походження набору %q", dataset.Origin)
	}
	if _, err := time.Parse(time.RFC3339, dataset.ObtainedAt); err != nil {
		return fmt.Errorf("некоректний час отримання набору %q", dataset.ObtainedAt)
	}
	if len(dataset.Values) < analyzer.MinCount || len(dataset.Values) > analyzer.MaxCount {
		return fmt.Errorf("кількість значень має бути в межах %d–%d", analyzer.MinCount, analyzer.MaxCount)
	}
	for _, value := range dataset.Values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("значення має бути скінченним числом")
		}
	}
	_, err := analyzer.NewGoldPriceSeries(dataset.Subject, dataset.Values)
	if err != nil {
		return err
	}
	return nil
}

func writeNewFile(path string, data []byte) (returnErr error) {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		if !ok {
			if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
				if returnErr == nil {
					returnErr = fmt.Errorf("не вдалося видалити неповний файл %q: %v", path, removeErr)
				} else {
					returnErr = fmt.Errorf("%w; не вдалося видалити неповний файл %q: %v", returnErr, path, removeErr)
				}
			}
		}
	}()
	if _, err := file.Write(data); err != nil {
		_ = file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	ok = true
	return nil
}
