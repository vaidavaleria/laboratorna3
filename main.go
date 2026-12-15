package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/goldprice"
	"lab2_variant14_gold/analyzer"
)

const (
	programName = "gold-price-analyzer"
	version     = "1.0.0"
	maxSubject  = 100
)

func main() {
	args := os.Args[1:]
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Помилка: потрібна підкоманда analyze, help або version")
		fmt.Fprintln(os.Stderr, "Спробуйте: go run . -- help")
		os.Exit(2)
	}

	switch args[0] {
	case "analyze":
		os.Exit(runAnalyze(args[1:], os.Stdout, os.Stderr))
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
		fmt.Fprintln(os.Stdout, "  go run . -- analyze -h")
		fmt.Fprintln(os.Stdout, "  go run . -- help")
		fmt.Fprintln(os.Stdout, "  go run . -- version")
		fmt.Fprintln(os.Stdout)
		fmt.Fprintln(os.Stdout, "Параметри analyze:")
		fmt.Fprintln(os.Stdout, "  --count    обов'язково, кількість значень від 5 до 100")
		fmt.Fprintln(os.Stdout, "  --subject  обов'язково, непорожній предметний параметр")
		fmt.Fprintln(os.Stdout, "  --seed     необов'язково, seed для відтворюваного генератора")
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
	flags.IntVar(&count, "count", 0, "кількість значень від 5 до 100")
	flags.StringVar(&subject, "subject", "", "рік аналізу")
	flags.Int64Var(&seed, "seed", 0, "фіксоване seed")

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
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "count":
			countSet = true
		case "subject":
			subjectSet = true
		case "seed":
			seedSet = true
		}
	})

	if !countSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не передано")
		return 2
	}
	if !subjectSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не передано")
		return 2
	}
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
	var err error
	if seedSet {
		prices, err = goldprice.GenerateWithSeed(count, subject, seed)
	} else {
		prices, err = goldprice.Generate(count, subject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
		return 3
	}
	if len(prices) != count {
		fmt.Fprintf(stderr, "Помилка: очікувалося %d значень, отримано %d\n", count, len(prices))
		return 4
	}

	series, err := analyzer.NewGoldPriceSeries(subject, prices)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка отримання або перевірки даних: %v\n", err)
		return 4
	}

	statistics, err := series.CalculateStatistics()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу статистики: %v\n", err)
		return 4
	}
	categories, err := series.CalculateCategories()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу категорій: %v\n", err)
		return 4
	}

	fmt.Fprintf(stdout, "\nЦіна грама золота за рік %q: [", series.Subject)
	for i, price := range series.Prices {
		if i > 0 {
			fmt.Fprint(stdout, ", ")
		}
		fmt.Fprintf(stdout, "%.2f", price)
	}
	fmt.Fprintln(stdout, "] PLN")
	fmt.Fprintf(stdout, "Кількість спостережень: %d\n", statistics.Count)
	fmt.Fprintf(stdout, "Сума: %.2f PLN\n", statistics.Sum)
	fmt.Fprintf(stdout, "Мінімальна ціна: %.2f PLN\n", statistics.Min)
	fmt.Fprintf(stdout, "Максимальна ціна: %.2f PLN\n", statistics.Max)
	fmt.Fprintf(stdout, "Середня ціна: %.2f PLN\n", statistics.Average)
	fmt.Fprintln(stdout, "Кількість значень за категоріями:")
	for _, category := range categories {
		fmt.Fprintf(stdout, "  %s: %d\n", category.Name, category.Count)
	}
	fmt.Fprintln(stdout, "\nПовтори:")
	repeats := series.CalculateRepeats()
	result := analyzer.AnalysisResult{
		Subject:    series.Subject,
		Prices:     series.Prices,
		Statistics: statistics,
		Categories: categories,
		Repeats:    repeats,
	}
	if len(result.Repeats) == 0 {
		fmt.Fprintln(stdout, "  повторів немає")
	} else {
		for _, repeat := range result.Repeats {
			fmt.Fprintf(stdout, "  %.2f PLN — %d появ(и)\n", repeat.Price, repeat.Frequency)
		}
	}
	return 0
}
