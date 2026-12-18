# Лабораторна робота № 4 — Варіант 14: Ціна золота

Програма аналізує навчальні ціни грама золота в PLN. Підтримує online-генерацію,
збереження набору у JSON та офлайн-переаналіз з безпечним HTML-звітом.

Потрібен Go 1.25 або новіший.

## Команди

```powershell
go run . -- analyze --count 20 --subject "2025"
go run . -- analyze --mode online --count 20 --subject "2025" --seed 42 --save dataset.json
go run . -- analyze --mode offline
go run . -- analyze --mode offline --input dataset.json --report report-offline.html
go run . -- analyze --mode online --count 20 --subject "2025" --report report-online.html
go run . -- analyze --mode online --count 20 --subject "2025" --save dataset.json --report report.html
go run . -- help
go run . -- analyze -h
go run . -- version
```

Шляхи обчислюються від поточного каталогу. Шляхи з пробілами беруть у лапки.
Наявні вихідні файли не перезаписуються.

## JSON-контракт

Приклад полів:

```json
{
  "schemaVersion": 1,
  "variantId": 14,
  "subject": "2025",
  "values": [245.75, 245.75, 365.2, 515.85, 165.4],
  "unit": "PLN",
  "origin": "generator",
  "obtainedAt": "2026-12-17T13:10:08+02:00",
  "seed": 42
}
```

- `schemaVersion` — підтримувана версією завантажувача схема `1`.
- `variantId` — має дорівнювати `14`.
- `subject` — рік або інший предметний параметр, 1–100 символів.
- `values` — первинні числа у початковому порядку, від 5 до 100 штук.
- `unit` — одиниця вимірювання `PLN`.
- `origin` завжди `generator`, навіть при офлайн-завантаженні.
- `obtainedAt` — час отримання набору у форматі RFC 3339.
- `seed` необов'язкове поле: його відсутність відрізняється від явного `0`.

Похідні показники не зберігаються. Суму, мінімум, максимум, середнє, категорії й
повтори офлайн-програма обчислює заново з `values`.

## Структура

- `main.go` — CLI та спільний сценарій online/offline.
- `dataset.go` — строгий JSON, межа 1 MiB і безпечний запис.
- `report.go` — формування даних представлення та рендеринг.
- `report-template.html` — локальний HTML-шаблон з вбудованим CSS.
- `analyzer/` — предметна модель і статистичні обчислення.

Шаблон читається через `embed`, тому локальний HTML не потребує сервера чи мережі.
Значення підставляються через `html/template`; довільні текстові дані екрануються
контекстно й не перетворюються на HTML/JS/CSS.

## Перевірка

```powershell
gofmt -l .
go test ./...
go vet ./...
go build -o analyzer.exe .
.\analyzer.exe analyze --mode offline --input dataset.json
$LASTEXITCODE
```

Предметна логіка винесена в пакет `analyzer`. Основний алгоритм лабораторної № 2
збережено: перевірка діапазону 100–600 PLN, підрахунок чотирьох категорій,
статистики та повторюваних цін.

Дані створює навчальний пакет
[`goldprice`](https://github.com/compilyator/VNTU_GoLang/tree/main/labs/Lab2Data/goldprice);
це синтетичні дані, а не фактичні ринкові ціни.

