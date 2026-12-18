package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"lab2_variant14_gold/analyzer"
)

const (
	programName = "gold-price-analyzer"
	version     = "2.0.0"
	maxSubject  = 100
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка: потрібна підкоманда analyze, repack, help або version")
		fmt.Fprintln(os.Stderr, "Спробуйте: go run . -- help")
		os.Exit(2)
	}

	switch args[0] {
	case "analyze":
		os.Exit(runAnalyze(args[1:], os.Stdout, os.Stderr))
	case "repack":
		os.Exit(runRepack(args[1:], os.Stdout, os.Stderr))
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "Помилка: підкоманда help не приймає параметрів")
			os.Exit(2)
		}
		fmt.Fprintln(os.Stdout, "Назва: gold-price-analyzer")
		fmt.Fprintln(os.Stdout, "Наскрізний варіант № 14: Ціна грама золота")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Використання:")
		fmt.Fprintln(os.Stdout, "  go run . -- analyze --count 20 --subject \"2025\"")
		fmt.Fprintln(os.Stdout, "  go run . -- analyze --count 20 --subject \"2025\" --seed 42")
		fmt.Fprintln(os.Stdout, "  go run . -- analyze --mode online --count 20 --subject \"2025\" --save dataset.json --report report.html")
		fmt.Fprintln(os.Stdout, "  go run . -- analyze --mode offline")
		fmt.Fprintln(os.Stdout, "  go run . -- analyze --mode offline --input dataset.json --report report-offline.html")
		fmt.Fprintln(os.Stdout, "  go run . -- repack --input dataset.json --output formatted.json --indent 4")
		fmt.Fprintln(os.Stdout, "  go run . -- analyze -h")
		fmt.Fprintln(os.Stdout, "  go run . -- help")
		fmt.Fprintln(os.Stdout, "  go run . -- version")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Параметри analyze:")
		fmt.Fprintln(os.Stdout, "  --count    обов'язково, кількість значень від 5 до 100")
		fmt.Fprintln(os.Stdout, "  --subject  обов'язково, непорожній предметний параметр")
		fmt.Fprintln(os.Stdout, "  --seed     необов'язково, seed для відтворюваного генератора")
		fmt.Fprintln(os.Stdout, "  --mode     online (типово) або offline")
		fmt.Fprintln(os.Stdout, "  --save     новий JSON-файл; лише для online")
		fmt.Fprintln(os.Stdout, "  --input    JSON-файл для offline; типово dataset.json")
		fmt.Fprintln(os.Stdout, "  --report   новий самодостатній HTML-файл")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Параметри repack:")
		fmt.Fprintln(os.Stdout, "  --input    обов'язковий шлях до вхідного JSON-набору")
		fmt.Fprintln(os.Stdout, "  --output   обов'язковий шлях нового JSON-файла")
		fmt.Fprintln(os.Stdout, "  --indent   обов'язковий відступ: 0 (компактно), 2 або 4 пробіли")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Наявні файли не перезаписуються.")
		os.Exit(0)
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(os.Stderr, "Помилка: підкоманда version не приймає параметрів")
			os.Exit(2)
		}
		fmt.Fprintf(os.Stdout, "%s %s\n", programName, version)
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "Помилка: невідома підкоманда %q\n", args[0])
		fmt.Fprintln(os.Stderr, "Спробуйте: go run . -- help")
		os.Exit(2)
	}
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("analyze", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {}

	count := 0
	subject := ""
	seed := int64(0)
	mode := "online"
	savePath := ""
	inputPath := "dataset.json"
	reportPath := ""
	flags.IntVar(&count, "count", 0, "кількість значень від 5 до 100")
	flags.StringVar(&subject, "subject", "", "рік аналізу")
	flags.Int64Var(&seed, "seed", 0, "фіксоване seed")
	flags.StringVar(&mode, "mode", "online", "режим online або offline")
	flags.StringVar(&savePath, "save", "", "шлях нового JSON-файла")
	flags.StringVar(&inputPath, "input", "dataset.json", "шлях JSON-файла")
	flags.StringVar(&reportPath, "report", "", "шлях нового HTML-звіту")

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(stdout, "Використання:")
			fmt.Fprintln(stdout, "  go run . -- analyze --count 20 --subject \"2025\"")
			fmt.Fprintln(stdout, "  go run . -- analyze --count 20 --subject \"2025\" --seed 42")
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, "Параметри:")
			fmt.Fprintln(stdout, "  --count    обов'язково, кількість значень від 5 до 100")
			fmt.Fprintln(stdout, "  --subject  обов'язково, непорожній предметний параметр")
			fmt.Fprintln(stdout, "  --seed     необов'язково, seed для відтворюваного генератора")
			fmt.Fprintln(stdout, "  --mode     online (типово) або offline")
			fmt.Fprintln(stdout, "  --save     новий JSON-файл; лише для online")
			fmt.Fprintln(stdout, "  --input    JSON-файл для offline; типово dataset.json")
			fmt.Fprintln(stdout, "  --report   новий самодостатній HTML-файл")
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві аргументи: %s\n", strings.Join(flags.Args(), " "))
		return 2
	}

	countSet := false
	subjectSet := false
	seedSet := false
	modeSet := false
	saveSet := false
	inputSet := false
	reportSet := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "count":
			countSet = true
		case "subject":
			subjectSet = true
		case "seed":
			seedSet = true
		case "mode":
			modeSet = true
		case "save":
			saveSet = true
		case "input":
			inputSet = true
		case "report":
			reportSet = true
		}
	})

	mode = strings.ToLower(strings.TrimSpace(mode))
	if modeSet && mode == "" {
		fmt.Fprintln(stderr, "Помилка: --mode не може бути порожнім")
		return 2
	}
	if mode != "online" && mode != "offline" {
		fmt.Fprintln(stderr, "Помилка: невідомий режим; використовуйте online або offline")
		return 2
	}
	if (saveSet || inputSet || subjectSet || countSet || seedSet) && mode == "offline" {
		if saveSet {
			fmt.Fprintln(stderr, "Помилка: --save заборонено в offline-режимі")
			return 2
		}
		if subjectSet {
			fmt.Fprintln(stderr, "Помилка: --subject заборонено в offline-режимі")
			return 2
		}
		if countSet {
			fmt.Fprintln(stderr, "Помилка: --count заборонено в offline-режимі")
			return 2
		}
		if seedSet {
			fmt.Fprintln(stderr, "Помилка: --seed заборонено в offline-режимі")
			return 2
		}
	}
	if mode == "offline" {
		if inputSet && strings.TrimSpace(inputPath) == "" {
			fmt.Fprintln(stderr, "Помилка: --input не може бути порожнім")
			return 2
		}
		if reportSet && strings.TrimSpace(reportPath) == "" {
			fmt.Fprintln(stderr, "Помилка: --report не може бути порожнім")
			return 2
		}
	} else {
		if !countSet {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не передано")
			return 2
		}
		if !subjectSet {
			fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не передано")
			return 2
		}
		if inputSet {
			fmt.Fprintln(stderr, "Помилка: --input заборонено в online-режимі")
			return 2
		}
		if saveSet && strings.TrimSpace(savePath) == "" {
			fmt.Fprintln(stderr, "Помилка: --save не може бути порожнім")
			return 2
		}
		if reportSet && strings.TrimSpace(reportPath) == "" {
			fmt.Fprintln(stderr, "Помилка: --report не може бути порожнім")
			return 2
		}
	}
	if saveSet && reportSet {
		saveAbs, err := filepath.Abs(savePath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: не вдалося перевірити шляхи: %v\n", err)
			return 2
		}
		reportAbs, err := filepath.Abs(reportPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: не вдалося перевірити шляхи: %v\n", err)
			return 2
		}
		if filepath.Clean(saveAbs) == filepath.Clean(reportAbs) {
			fmt.Fprintln(stderr, "Помилка: --save і --report не можуть вказувати на один файл")
			return 2
		}
	}
	if mode == "offline" && reportSet {
		inputAbs, err := filepath.Abs(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: не вдалося перевірити шляхи: %v\n", err)
			return 2
		}
		reportAbs, err := filepath.Abs(reportPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: не вдалося перевірити шляхи: %v\n", err)
			return 2
		}
		if filepath.Clean(inputAbs) == filepath.Clean(reportAbs) {
			fmt.Fprintln(stderr, "Помилка: --input і --report не можуть вказувати на один файл")
			return 2
		}
	}

	var dataset Dataset
	var err error
	if mode == "offline" {
		dataset, err = readDataset(inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання даних: %v\n", err)
			return 1
		}
	} else {
		if count < 5 || count > 100 {
			fmt.Fprintln(stderr, "Помилка: count має бути в межах 5–100")
			return 2
		}
		subject = strings.TrimSpace(subject)
		if subject == "" {
			fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім")
			return 2
		}
		if utf8.RuneCountInString(subject) > maxSubject {
			fmt.Fprintf(stderr, "Помилка: довжина --subject не може перевищувати %d символів\n", maxSubject)
			return 2
		}
		var prices []float64
		if seedSet {
			prices, err = goldprice.GenerateWithSeed(count, subject, seed)
		} else {
			prices, err = goldprice.Generate(count, subject)
		}
		if err != nil {
			fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
			return 1
		}
		if len(prices) != count {
			fmt.Fprintf(stderr, "Помилка: очікувалося %d значень, отримано %d\n", count, len(prices))
			return 1
		}
		series, validateErr := analyzer.NewGoldPriceSeries(subject, prices)
		if validateErr != nil {
			fmt.Fprintf(stderr, "Помилка отримання або перевірки даних: %v\n", validateErr)
			return 1
		}
		prices = series.Prices
		var seedPtr *int64
		if seedSet {
			seedPtr = &seed
		}
		dataset = newDataset(subject, prices, time.Now(), seedPtr)
	}

	series, err := analyzer.NewGoldPriceSeries(dataset.Subject, dataset.Values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка отримання або перевірки даних: %v\n", err)
		return 1
	}
	statistics, err := series.CalculateStatistics()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу статистики: %v\n", err)
		return 1
	}
	categories, err := series.CalculateCategories()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу категорій: %v\n", err)
		return 1
	}
	repeats := series.CalculateRepeats()
	result := analyzer.AnalysisResult{Subject: series.Subject, Prices: series.Prices, Statistics: statistics, Categories: categories, Repeats: repeats}

	printAnalysis(stdout, result)

	var jsonData []byte
	if mode == "online" && saveSet {
		jsonData, err = marshalDataset(dataset)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка: %v\n", err)
			return 1
		}
	}
	var reportData []byte
	if reportSet {
		reportData, err = renderReport(dataset, result, mode, time.Now())
		if err != nil {
			fmt.Fprintf(stderr, "Помилка шаблону або рендерингу: %v\n", err)
			return 1
		}
	}
	jsonSaved := false
	if jsonData != nil {
		if err := writeNewFile(savePath, jsonData); err != nil {
			fmt.Fprintf(stderr, "Помилка запису JSON-файла %q: %v\n", savePath, err)
			return 1
		}
		jsonSaved = true
		fmt.Fprintf(stdout, "JSON-набір збережено: %s\n", savePath)
	}
	if reportData != nil {
		if err := writeNewFile(reportPath, reportData); err != nil {
			if jsonSaved {
				fmt.Fprintf(stderr, "JSON-файл вже створено: %s\n", savePath)
			}
			fmt.Fprintf(stderr, "Помилка запису HTML-файла %q: %v\n", reportPath, err)
			return 1
		}
		fmt.Fprintf(stdout, "HTML-звіт збережено: %s\n", reportPath)
	}
	return 0
}

func runRepack(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("repack", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {}

	inputPath := ""
	outputPath := ""
	indent := 0
	flags.StringVar(&inputPath, "input", "", "шлях до вхідного JSON-набору")
	flags.StringVar(&outputPath, "output", "", "шлях нового JSON-файла")
	flags.IntVar(&indent, "indent", 0, "відступ: 0, 2 або 4 пробіли")

	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			fmt.Fprintln(stdout, "Використання:")
			fmt.Fprintln(stdout, "  go run . -- repack --input dataset.json --output formatted.json --indent 4")
			fmt.Fprintln(stdout, "Параметри --input, --output і --indent обов'язкові.")
			fmt.Fprintln(stdout, "--indent: 0 для компактного JSON, 2 або 4 пробіли на рівень.")
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві аргументи: %s\n", strings.Join(flags.Args(), " "))
		return 2
	}

	inputSet := false
	outputSet := false
	indentSet := false
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "input":
			inputSet = true
		case "output":
			outputSet = true
		case "indent":
			indentSet = true
		}
	})
	if !inputSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --input не передано")
		return 2
	}
	if !outputSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --output не передано")
		return 2
	}
	if !indentSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --indent не передано")
		return 2
	}
	if strings.TrimSpace(inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: --input не може бути порожнім")
		return 2
	}
	if strings.TrimSpace(outputPath) == "" {
		fmt.Fprintln(stderr, "Помилка: --output не може бути порожнім")
		return 2
	}
	if indent != 0 && indent != 2 && indent != 4 {
		fmt.Fprintln(stderr, "Помилка: --indent має бути 0, 2 або 4")
		return 2
	}

	dataset, err := readDataset(inputPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка читання даних: %v\n", err)
		return 1
	}
	data, err := marshalDatasetWithIndent(dataset, indent)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка форматування JSON: %v\n", err)
		return 1
	}
	if err := writeNewFile(outputPath, data); err != nil {
		fmt.Fprintf(stderr, "Помилка запису JSON-файла %q: %v\n", outputPath, err)
		return 1
	}
	fmt.Fprintf(stdout, "JSON-набір переформатовано та збережено: %s\n", outputPath)
	return 0
}

func printAnalysis(stdout io.Writer, result analyzer.AnalysisResult) {
	fmt.Fprintf(stdout, "\nЦіна грама золота за рік %q: [", result.Subject)
	for i, price := range result.Prices {
		if i > 0 {
			fmt.Fprint(stdout, ", ")
		}
		fmt.Fprintf(stdout, "%.2f", price)
	}
	fmt.Fprintln(stdout, "] PLN")
	fmt.Fprintf(stdout, "Кількість спостережень: %d\n", result.Statistics.Count)
	fmt.Fprintf(stdout, "Сума: %.2f PLN\n", result.Statistics.Sum)
	fmt.Fprintf(stdout, "Мінімальна ціна: %.2f PLN\n", result.Statistics.Min)
	fmt.Fprintf(stdout, "Максимальна ціна: %.2f PLN\n", result.Statistics.Max)
	fmt.Fprintf(stdout, "Середня ціна: %.2f PLN\n", result.Statistics.Average)
	fmt.Fprintln(stdout, "Кількість значень за категоріями:")
	for _, category := range result.Categories {
		fmt.Fprintf(stdout, "  %s: %d\n", category.Name, category.Count)
	}
	fmt.Fprintln(stdout, "\nПовтори:")
	if len(result.Repeats) == 0 {
		fmt.Fprintln(stdout, "  повторів немає")
	} else {
		for _, repeat := range result.Repeats {
			fmt.Fprintf(stdout, "  %.2f PLN — %d появ(и)\n", repeat.Price, repeat.Frequency)
		}
	}
}
