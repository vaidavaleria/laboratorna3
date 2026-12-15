package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/books"
	"github.com/viktoriaplakida-code/laba3/analyzer"
)

const (
	appName = "Книжковий каталог"
	version = "lab-03"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) == 0 {
		printHelp(stdout)
		return 2
	}

	switch args[0] {
	case "analyze":
		return runAnalyze(args[1:], stdout, stderr)
	case "help":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда help не приймає параметри.")
			return 2
		}
		printHelp(stdout)
		return 0
	case "version":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "Помилка: підкоманда version не приймає параметри.")
			return 2
		}
		fmt.Fprintln(stdout, appName+" "+version)
		return 0
	default:
		fmt.Fprintf(stderr, "Помилка: невідома підкоманда %q.\n", args[0])
		return 2
	}
}

func printHelp(w io.Writer) {
	fmt.Fprintf(w, "%s — Варіант 29: Книжковий каталог\n", appName)
	fmt.Fprintln(w, "Підкоманди:")
	fmt.Fprintln(w, "  analyze  проаналізувати кількість сторінок книг")
	fmt.Fprintln(w, "  help     показати довідку")
	fmt.Fprintln(w, "  version  показати версію")
	fmt.Fprintln(w, "\nВикористання:")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Вінниця\"")
	fmt.Fprintln(w, "  go run . -- analyze --count 20 --subject \"Вінниця\" --seed 42")
}

func runAnalyze(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	count := 0
	subject := ""
	seed := int64(0)
	hasSeed := false

	fs.IntVar(&count, "count", 0, "кількість книг від 5 до 100")
	fs.StringVar(&subject, "subject", "", "категорія книг")
	fs.Func("seed", "seed для відтворюваної генерації", func(value string) error {
		var err error
		seed, err = parseSeed(value)
		if err != nil {
			return err
		}
		hasSeed = true
		return nil
	})
	fs.Usage = func() {
		fmt.Fprintln(stdout, "Використання:")
		fmt.Fprintln(stdout, "  analyze --count <5-100> --subject <категорія> [--seed <число>]")
		fmt.Fprintln(stdout, "\nПараметри:")
		fmt.Fprintln(stdout, "  --count   кількість книг від 5 до 100")
		fmt.Fprintln(stdout, "  --subject категорія книг")
		fmt.Fprintln(stdout, "  --seed    необов'язковий seed")
	}

	if err := fs.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintln(stderr, "Помилка: неправильні аргументи або прапорець.")
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "Помилка: зайві аргументи: %q.\n", strings.Join(fs.Args(), " "))
		return 2
	}

	countSet := false
	subjectSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "count" {
			countSet = true
		}
		if f.Name == "subject" {
			subjectSet = true
		}
	})
	if !countSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --count не передано.")
		return 2
	}
	if count < 5 || count > 100 {
		fmt.Fprintln(stderr, "Помилка: --count має бути від 5 до 100.")
		return 2
	}
	if !subjectSet {
		fmt.Fprintln(stderr, "Помилка: обов'язковий прапорець --subject не передано.")
		return 2
	}
	subject = strings.TrimSpace(subject)
	if subject == "" {
		fmt.Fprintln(stderr, "Помилка: --subject не може бути порожнім.")
		return 2
	}
	if utf8.RuneCountInString(subject) > 100 {
		fmt.Fprintln(stderr, "Помилка: --subject не може бути довшим за 100 символів.")
		return 2
	}

	var values []int
	var err error
	if hasSeed {
		values, err = books.GenerateWithSeed(count, subject, seed)
	} else {
		values, err = books.Generate(count, subject)
	}
	if err != nil {
		fmt.Fprintf(stderr, "Помилка генерації: %v\n", err)
		return 2
	}

	dataset, err := analyzer.NewBookDataset(subject, values)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
		return 3
	}
	report, err := dataset.Analyze()
	if err != nil {
		fmt.Fprintf(stderr, "Помилка аналізу: %v\n", err)
		return 3
	}
	printReport(stdout, subject, report)
	return 0
}

func parseSeed(value string) (int64, error) {
	seed, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("значення seed має бути цілим числом")
	}
	return seed, nil
}

func printReport(w io.Writer, subject string, report analyzer.BookReport) {
	fmt.Fprintf(w, "Книжкова категорія: %s\n", subject)
	fmt.Fprintf(w, "Кількість книг: %d\n", report.Count)
	fmt.Fprintln(w, "Кількість сторінок кожної книги:")
	for i, pages := range report.Pages {
		fmt.Fprintf(w, "Книга №%d: %d сторінок (%s)\n", i+1, pages, analyzer.CategoryName(pages))
	}
	fmt.Fprintf(w, "\nСума сторінок: %d\n", report.Sum)
	fmt.Fprintf(w, "Мінімум: %d сторінок\n", report.Min)
	fmt.Fprintf(w, "Максимум: %d сторінок\n", report.Max)
	fmt.Fprintf(w, "Середнє: %.2f сторінок\n", report.Average)
	fmt.Fprintln(w, "\nКАТЕГОРІЇ КНИГ")
	for _, category := range report.Categories {
		fmt.Fprintf(w, "%s (%s): %d\n", category.Name, category.Range, category.Count)
	}
	fmt.Fprintln(w, "\nПОВТОРИ")
	if len(report.Repeats) == 0 {
		fmt.Fprintln(w, "Повторів немає.")
	} else {
		for _, repeat := range report.Repeats {
			fmt.Fprintf(w, "%d сторінок — %d раз(и)\n", repeat.Pages, repeat.Count)
		}
	}
	fmt.Fprintln(w, "\nПЕРЕВІРКА МЕЖ КАТЕГОРІЙ")
	for _, pages := range []int{150, 151, 400, 401, 800, 801} {
		fmt.Fprintf(w, "%d сторінок -> %s\n", pages, analyzer.CategoryName(pages))
	}
}
