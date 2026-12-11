# ПОС — Преподавательская Оценка Студентов

Консольное приложение для учёта преподавательской оценки студентов: управление списком студентов и рубрикатором критериев, выставление, исправление и отмена оценок с защитой доменных инвариантов, вычисление итогового балла по настраиваемым правилам и экспорт ведомости в CSV / JSON.

## Стек

- **Go 1.24** (стандартная библиотека: `encoding/csv`, `encoding/json`, `bufio`, `flag`, `testing`)
- **go.uber.org/dig** — DI-контейнер (изолирован строго в composition root `internal/bootstrap`)

---

## Запуск

### Интерактивное меню

```bash
go run ./cmd/pos
```

### Сквозной демо-сценарий (`--demo`)

Запускает полный сценарий без ручного ввода: создание студентов и рубрикатора → выставление оценок → демонстрация отклонения нарушений доменных инвариантов → исправление оценки → расчёт итога под разными стратегиями и декоратором округления → экспорт в `results/demo-grades.csv` и `results/demo-grades.json`:

```bash
go run ./cmd/pos --demo
```

При необходимости можно переопределить директорию экспорта:

```bash
go run ./cmd/pos --demo --export-dir ./out
```

### Сборка бинарного файла

```bash
go build -o bin/pos ./cmd/pos
./bin/pos
./bin/pos --demo
```

### Пункты консольного меню

```text
1  - Add student
2  - Show students
3  - Remove student
4  - Add criterion
5  - Show rubric
6  - Remove criterion
7  - Evaluate student
8  - Show evaluations
9  - Correct evaluation
10 - Cancel evaluation
11 - Show final grades
12 - Change grading strategy
13 - Toggle HSE strict rounding (<4 floors down) [OFF/ON]
14 - Export final grades
15 - Run demo scenario
0  - Exit
```

- Дробные числа принимаются как через точку, так и через запятую (`0.3` и `0,3`).
- Файлы экспорта сохраняются в директорию `results/` (по умолчанию `results/grades.csv` или `results/grades.json`); полный путь печатается после выгрузки.

---

## Тесты, покрытие и проверка зависимостей

Запуск всех unit- и интеграционных тестов с детектором гонок и статистикой покрытия:

```bash
go vet ./...
go test -v -race -cover ./...
```

Подробный отчёт о покрытии по функциям:

```bash
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
```

Проверка направления зависимостей между слоями через граф импортов Go:

```bash
go list -f '{{.ImportPath}} -> {{.Imports}}' ./...
```

Что покрыто тестами:

- `internal/domain/domain_test.go` — Value Objects (`Score`, `Weight`, `FinalGrade`, граничные значения, `NaN`/`Inf`, нормализация `-0.0`, равенство по значению), Entity (`Student`, `Criterion`, `Evaluation`), инварианты агрегата `Rubric` (уникальные имена без учёта регистра, сумма весов ≤ 1, защитные копии), `EvaluationFactory` (запрет балла `12/10`, запрет критерия вне рубрикатора, инъекция `Clock`), `Evaluation.Correct`, обе стратегии (`WeightedSumStrategy`, `CompletedCriteriaStrategy`), декоратор `HSERoundingDecorator` и проверки согласованности в `FinalGradeCalculator`.
- `internal/application/facade_test.go` — сквозные сценарии через `GradingFacade`: пересчёт итога после исправления и отмены оценки, запрет повторной оценки по паре `(студент, критерий)`, запрет удаления критерия с существующими оценками, каскадное удаление оценок при удалении студента, переключение стратегии и декоратора, экспорт через порт.
- `internal/infrastructure/persistence/persistence_test.go` — порядок хранения и изоляция (защитное клонирование: мутация возвращённой сущности без `Save` не портит состояние хранилища).
- `internal/infrastructure/export/export_test.go` — форматирование и экранирование RFC 4180 CSV и JSON, пустая выборка, создание вложенных директорий, обработка ошибок записи.
- `internal/infrastructure/console/console_test.go` — полный интерактивный прогон меню (включая запятые в дробных числах, ошибки ввода, защиту от path traversal, EOF) и демо-сценарий.
- `internal/bootstrap/bootstrap_test.go` и `cmd/pos/main_test.go` — сборка графа через `go.uber.org/dig`, подмена портов (`Clock` и `ResultExporter`) в DI-контейнере, обработка CLI-флагов.

---

## Доменная модель (DDD)

### Ubiquitous Language

| Термин предметной области | Тип в коде | Роль |
|---|---|---|
| студент | `domain.Student` | кого оценивают (ФИО и академическая группа) |
| рубрикатор | `domain.Rubric` | набор критериев оценивания курса |
| критерий | `domain.Criterion` | за что ставят балл (`maxScore` и `Weight`) |
| вклад (вес) | `domain.Weight` | доля критерия в итоге в диапазоне `(0, 1]` |
| балл | `domain.Score` | числовое значение в пределах `[0, maxScore]` |
| оценка | `domain.Evaluation` | факт выставления балла студенту по критерию (с датой и опциональным комментарием) |
| итог | `domain.FinalGrade` | вычисляемый результат студента по 10-балльной шкале |
| расчёт итога | `domain.FinalGradeCalculator` | Domain Service, проверяющий согласованность и вычисляющий `FinalGrade` |

### Карта пакета `internal/domain`

```text
internal/domain
  ids.go                    Типизированные идентификаторы: StudentID, CriterionID, EvaluationID
  score.go                  Value Object: Score
  weight.go                 Value Object: Weight
  final_grade.go            Value Object: FinalGrade
  student.go                Entity / Aggregate Root: Student
  criterion.go              Entity (внутри агрегата Rubric): Criterion
  rubric.go                 Aggregate Root: Rubric
  evaluation.go             Entity / Aggregate Root: Evaluation
  evaluation_factory.go     Factory: EvaluationFactory + Clock
  grading_strategy.go       Strategy: GradingStrategy, WeightedSumStrategy, CompletedCriteriaStrategy
  grade_decorator.go        Decorator: HSERoundingDecorator
  final_grade_calculator.go Domain Service: FinalGradeCalculator
  repository.go             Вторичные порты: StudentRepository, RubricRepository, EvaluationRepository
  errors.go                 Типизированная ошибка домена DomainError / ErrValidation
```

### Entity и Value Object

- **Value Object** — неизменяемое значение без собственной идентичности, сравнивается по содержимому, валидирует себя при создании. Все поля неэкспортируемые, поэтому внешний код не может создать невалидный объект или изменить его напрямую:
  - `Score` хранит `value` и `maxScore`, гарантирует `0 <= value <= maxScore` и `maxScore > 0`, предоставляет `Ratio()`. Два `Score(8, 10)` равны по значению (`s1 == s2`). При исправлении оценки создаётся новый `Score`.
  - `Weight` гарантирует принадлежность веса интервалу `(0, 1]`.
  - `FinalGrade` гарантирует нахождение результата в `[0, 10]`, хранит точное и округлённое значения; метод `WithRounded` возвращает новый неизменяемый `FinalGrade`.
  - Типизированные идентификаторы `StudentID`, `CriterionID`, `EvaluationID` устраняют *primitive obsession* — компилятор не позволяет перепутать ID студента и ID критерия.
- **Entity** — объект с устойчивой идентичностью и жизненным циклом, сравнивается по ID (`SameIdentity`):
  - `Student` — идентифицируется `StudentID`.
  - `Criterion` — идентифицируется `CriterionID` внутри `Rubric`.
  - `Evaluation` — идентифицируется `EvaluationID`; при вызове `Correct(...)` её балл и комментарий меняются, но это остаётся та же самая оценка с тем же ID.

### Границы агрегатов

- **`Rubric` (Aggregate Root для `Criterion`)**: конструктор `newCriterion` неэкспортируемый (`package-private`), поэтому создать критерий можно только через `rubric.AddCriterion(...)`. Это гарантирует соблюдение инвариантов агрегата — уникальность названий и ограничение на сумму весов `<= 1.0`.
- **`Student`**: отдельный агрегат со своим `StudentRepository`.
- **`Evaluation`**: отдельный агрегат со своим `EvaluationRepository`, ссылается на студента и критерий по `StudentID` и `CriterionID`. Хранение оценок отдельно от `Student` и `Rubric` не раздувает ни один из агрегатов и позволяет независимо работать с ведомостью.

### Инварианты модели

1. **Балл в пределах критерия (`0 <= score <= maxScore`)** — проверяется в `NewScore` как при создании оценки через `EvaluationFactory`, так и при исправлении через `Evaluation.Correct`.
2. **Оценка только по критерию из рубрикатора** — `Evaluation` не имеет экспортируемого конструктора; единственный способ создать её извне домена — `EvaluationFactory.Create(...)`, который извлекает критерий из `Rubric` и берёт его `MaxScore`.
3. **Нельзя исправить оценку по чужому критерию** — `Evaluation.Correct` сверяет `criterion.ID() == e.criterionID`.
4. **Ограничения рубрикатора** — `maxScore > 0`, `weight ∈ (0, 1]`, сумма весов всех критериев `<= 1.0`, названия критериев уникальны без учёта регистра. При нарушении инварианта `Rubric` остаётся неизменным.
5. **Одна оценка на пару `(студент, критерий)`** — повторная оценка отклоняется с подсказкой исправить существующую.
6. **Ссылочная целостность** — нельзя удалить критерий, пока на него ссылаются оценки; при удалении студента его оценки удаляются каскадно.
7. **Согласованность итога** — итог не хранится в базе/памяти, а всегда вычисляется заново в `FinalGradeCalculator` из текущего набора оценок после проверки, что все оценки принадлежат данному студенту, их критерии присутствуют в рубрикаторе, нет дублей критериев и `Score` валиден.

### Формулы расчёта итога (`FinalGradeCalculator`)

Пусть для каждой оценки вычислена доля `ratio = score / maxScore`.

1. **Weighted sum** (по умолчанию): `10 * sum(weight_i * ratio_i)` по всем оценкам студента. Неоценённый критерий даёт `0` (накопленный итог за курс).
2. **Current grade (evaluated criteria only)**: `10 * sum(weight_i * ratio_i) / sum(weight_i)` только по уже оценённым критериям (текущая успеваемость). Если оценок нет, итог равен `0`.

По умолчанию применяется стандартное арифметическое округление (`5.5 -> 6`, `3.8 -> 4`). При включении декоратора **HSE rounding** оценки строго ниже `4.0` округляются вниз (`3.8 -> 3`), а оценки `>= 4.0` сохраняют арифметическое округление.

---

## Архитектура: Ports and Adapters (Hexagonal)

### Структура слоёв

```text
hse-pos/
├── cmd/pos/                         Точка входа (парсинг флагов --demo, --export-dir)
└── internal/
    ├── domain/                      Ядро: Entity, VO, инварианты, Factory, Strategy,
    │                                Decorator, Domain Service, порты репозиториев
    ├── application/                 Use cases: GradingFacade, DTO StudentResult,
    │                                порт ResultExporter, ExportError
    ├── infrastructure/              Адаптеры:
    │   ├── persistence/             Вторичные адаптеры: in-memory репозитории с клонированием
    │   ├── export/                  Вторичные адаптеры: Template Method (CSV / JSON)
    │   └── console/                 Первичный адаптер: консольное меню, форматирование, демо
    └── bootstrap/                   Composition Root: сборка графа через go.uber.org/dig
```

### Направление зависимостей

Зависимости направлены строго внутрь — к домену:

```text
cmd/pos ──▶ bootstrap ──┬──▶ infrastructure/console ──┐
                        ├──▶ infrastructure/export  ──┼──▶ application ──▶ domain
                        └──▶ infrastructure/persistence ──────────────────▶ domain
```

- `internal/domain` зависит **только от стандартной библиотеки Go** — в нём нет консольного ввода-вывода, работы с файлами, CSV/JSON и DI-контейнера.
- `internal/application` зависит **только от `internal/domain`** и объявляет выходной порт `ResultExporter`.
- `internal/infrastructure/*` реализуют порты (`persistence`, `export`) и вызывают фасад (`console`).
- `internal/bootstrap` — единственное место в проекте, которое импортирует `go.uber.org/dig` и связывает конкретные адаптеры с портами.

### DI-контейнер (`go.uber.org/dig`)

В `internal/bootstrap/bootstrap.go` контейнер `dig.New()` регистрирует конструкторы домена, адаптеров репозиториев (под интерфейсами `domain.StudentRepository`, `domain.RubricRepository`, `domain.EvaluationRepository`), экспорта (`[]application.ResultExporter`), `application.NewGradingFacade` и `console.NewApp`. Все бизнес-конструкторы остаются обычными Go-функциями без зависимости от `dig`, что позволяет легко тестировать домен напрямую и подменять порты в `bootstrap_test.go` (например, подставлять фиксированный `Clock` и фейковый `ResultExporter`).

---

## Паттерны GoF

| Группа | Паттерн | Реализация | Какую боль закрывает |
|---|---|---|---|
| Порождающий | **Factory** | `domain.EvaluationFactory` | У `Evaluation` нет экспортируемого конструктора: фабрика выступает единой точкой создания, проверяя наличие критерия в `Rubric`, строя `Score` с правильным `maxScore` и проставляя дату через внедрённый `Clock`. |
| Структурный | **Facade** | `application.GradingFacade` | Без фасада консольный адаптер должен был бы напрямую координировать 3 репозитория, фабрику, калькулятор, стратегии, декоратор и экспортёры, размазывая по UI проверку дублей, запрет удаления оценённого критерия и каскадное удаление. |
| Структурный | **Decorator** | `domain.HSERoundingDecorator` | Оборачивает любую `GradingStrategy`, реализуя тот же интерфейс, и добавляет правило ВШЭ (оценки `< 4.0` округляются вниз). Позволяет включать/выключать модификатор в рантайме поверх любой стратегии без комбинаторного взрыва подклассов. |
| Поведенческий | **Strategy** | `domain.GradingStrategy` (`WeightedSumStrategy`, `CompletedCriteriaStrategy`) | Изолирует сменяемый алгоритм расчёта итога от `FinalGradeCalculator`: проверки согласованности остаются общими, а правило расчёта переключается в меню или расширяется новым типом без изменения калькулятора. |
| Поведенческий | **Template Method** | `export.FileResultExporter` + `export.ExportFormat` (`CSVFormat`, `JSONFormat`) | Выносит общий каркас файлового экспорта (разрешение пути, создание каталога, буферизованная запись `Header → Rows → Footer`, закрытие файла, удаление битого файла при ошибке, обёртка в `ExportError`) в `FileResultExporter.Export`. В Go без наследования шаблонный метод реализован идиоматично через композицию с интерфейсом шагов `ExportFormat`. |

---

## Сознательные упрощения и точки расширения

- **Хранение в памяти:** репозитории работают в памяти с защитным клонированием сущностей. Для перехода на SQLite/PostgreSQL или JSON-файл достаточно написать новые адаптеры в `internal/infrastructure/persistence` и переключить провайдеры в `internal/bootstrap` — `domain` и `application` не изменятся.
- **Один рубрикатор на курс:** для поддержки нескольких курсов достаточно расширить `RubricRepository` поиском по `CourseID`.
- **Новое правило расчёта или модификатор:** достаточно реализовать интерфейс `domain.GradingStrategy` (либо новый декоратор поверх него) и зарегистрировать в `bootstrap.defaultStrategies`.
- **Новый формат выгрузки (например, Markdown/TSV):** достаточно реализовать `export.ExportFormat` (4 небольших метода) и передать его в `export.NewFileResultExporter` в `bootstrap.defaultExporters`.
