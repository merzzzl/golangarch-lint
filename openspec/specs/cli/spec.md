# cli specification

## Purpose

Описать действия golangarch-lint, аргументы, текстовую диагностику и коды завершения для локальной работы и CI. Общие модели отчёта находятся в internal/models.

## Requirements

### Requirement: Supported commands and arguments

CLI SHALL принимать действия --format, --docs, --lint, общий --config и --help с необязательным root по умолчанию ".". Действия SHALL комбинироваться; flags SHALL предшествовать единственному root, который становится абсолютным. Флаги SHALL требовать двойного дефиса. Старые подкоманды, JSON/report-format flags и --output SHALL NOT поддерживаться.

#### Scenario: Lint with default root
- **WHEN** запускается golangarch-lint --lint
- **THEN** проверяется текущий каталог

#### Scenario: Invalid invocation
- **WHEN** флаг неизвестен, использован одиночный дефис, root больше одного или аргумент флага неверен
- **THEN** выводятся help и сообщение об ошибке в stderr, exit code равен 2 и действия не выполняются

#### Scenario: Removed migration surface
- **WHEN** передан неизвестный --migrate либо --output
- **THEN** CLI не запускает миграцию и возвращает help/ошибку с кодом 2

#### Scenario: No selected action
- **WHEN** валидный запуск не содержит ни одного активного --format, --docs или --lint
- **THEN** выводится help в stdout с кодом 0 без загрузки конфигурации и без действий

#### Scenario: Explicit help
- **WHEN** передан --help с корректными аргументами
- **THEN** выводится help с кодом 0, никакие действия не выполняются

#### Scenario: Several actions
- **WHEN** переданы --lint --format --docs
- **THEN** выбраны все три действия без необходимости отдельных запусков

### Requirement: Configuration discovery and path resolution

Действия SHALL использовать явный --config либо первый существующий .golangarch.yml, затем .golangarch.yaml в root. Относительный --config SHALL разрешаться относительно рабочего каталога. Схема SHALL принимать только строковую версию draft-01. Format SHALL не требовать go.mod и не раскрывать placeholders; docs/lint SHALL сохранять module-aware загрузку.

#### Scenario: Both default configurations exist
- **WHEN** оба стандартных файла существуют и --config отсутствует
- **THEN** используется .golangarch.yml

#### Scenario: Missing default configuration
- **WHEN** действие выбрано, но ни одного стандартного файла нет и --config отсутствует
- **THEN** CLI возвращает config error в stderr с кодом 2

#### Scenario: Explicit config outside root
- **WHEN** --config является относительным путём
- **THEN** файл ищется относительно cwd независимо от позиционного root

### Requirement: Structured and text reports

Lint SHALL всегда выводить только текстовый отчёт в stdout: строки pos: severity [check] message и итог N error(s), M warning(s). JSON-сериализация и выбор формата SHALL NOT поддерживаться. Отдельные format/docs SHALL выводить понятные сообщения со своими целевыми путями, а не lint-отчёт.

#### Scenario: Clean JSON report
- **WHEN** передан --json или старый флаг выбора JSON-отчёта
- **THEN** CLI выдаёт help и ошибку аргументов с кодом 2 вместо JSON

#### Scenario: Diagnostics without source positions
- **WHEN** нарушение относится к файловой структуре, а не AST-узлу
- **THEN** pos содержит путь без обязательной строки/колонки, provenance правила сохраняется в модели диагностики

#### Scenario: Clean text report
- **WHEN** --lint не находит нарушений
- **THEN** stdout заканчивается строкой 0 error(s), 0 warning(s)

### Requirement: Diagnostic ordering and severity

CLI SHALL сортировать findings по path, pos, check, message. Severity warning SHALL учитываться в warning count, прочие SHALL нормализоваться в error и error count. Rule-overlap и ast-call-unresolved SHALL оставаться warnings. Удалённые layout-scattered и старые call-unresolved SHALL не возвращаться. Изменение CLI SHALL NOT менять provenance правил.

#### Scenario: Warning-only overlap
- **WHEN** файл проходит все совпавшие политики, но имеет overlap warning
- **THEN** error count равен 0, warning count положителен и exit code равен 0

#### Scenario: Overlap and violation
- **WHEN** хотя бы одна из совпавших политик нарушена
- **THEN** текстовый отчёт содержит warning и error, exit code равен 1

#### Scenario: Multiple findings
- **WHEN** проверки добавили diagnostics в произвольном порядке
- **THEN** итоговый текст сортируется по path, pos, check, message и считает errors отдельно от warnings

### Requirement: Exit codes and operational errors

CLI SHALL возвращать 0 при успешных действиях/help, 1 при архитектурных errors lint и 2 при ошибках аргументов, конфигурации, загрузки, filesystem, синтаксиса или записи. Warnings SHALL NOT давать код 1. Операционная ошибка SHALL прекращать следующие действия. Уже успешно записанные предыдущими действиями файлы SHALL не откатываться.

#### Scenario: Warnings only
- **WHEN** lint-отчёт содержит только warnings
- **THEN** CLI завершается с кодом 0

#### Scenario: Architecture violation
- **WHEN** --lint находит хотя бы одну error-диагностику
- **THEN** выводится текстовый отчёт и exit code равен 1

#### Scenario: Project loading fails
- **WHEN** нужный исходник нельзя прочитать/разобрать либо включённый AST-этап не может загрузить типы
- **THEN** CLI выдаёт операционную ошибку с кодом 2

### Requirement: Draft release identification

Документация конфигурации SHALL обозначать единственную допустимую версию схемы как draft-01. Идентификатор схемы SHALL NOT подменять версию опубликованного проекта или означать совместимость неподдерживаемых конфигураций.

#### Scenario: Release instructions
- **WHEN** пользователь читает инструкции по версии конфигурации
- **THEN** примеры содержат `version: "draft-01"`, а публикация версии проекта не подразумевается

### Requirement: Ordered composable actions

Выбранные действия SHALL выполняться в порядке format → docs → lint независимо от порядка флагов. Невыбранные действия SHALL NOT запускаться. Docs/lint после format SHALL использовать его успешно записанный семантически эквивалентный конфиг. Повторный флаг SHALL не запускать действие дважды.

#### Scenario: All actions
- **WHEN** переданы --lint --docs --format
- **THEN** сначала форматируется YAML, затем генерируется GOLANGARCH.md, затем выполняется lint

#### Scenario: Failed format
- **WHEN** --format завершается операционной ошибкой при выбранных --docs и --lint
- **THEN** следующие действия не выполняются

#### Scenario: Format then failed docs
- **WHEN** format успешен, а docs не смог записать GOLANGARCH.md
- **THEN** lint не выполняется, форматированный YAML сохраняется и exit code равен 2
