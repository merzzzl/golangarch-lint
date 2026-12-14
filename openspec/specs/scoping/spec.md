# scoping specification

## Purpose

Определить пакетный выбор через for, локальные exclude и вложенный layout, файловые границы source-проверок, независимые совпадения и sibling-local fallback.

## Requirements

### Requirement: Filesystem selection boundaries

Сканирование SHALL сохранять root-relative пути с / и учитывать нескрытые нетестовые .go-файлы. Скрытые каталоги SHALL не обходиться, symlink-каталоги SHALL не разыменовываться. Rules.for и ast.for SHALL сопоставляться с каталогами пакетов относительно корня проекта; layout.for — с файловыми/каталоговыми путями относительно выбранной базы. Наличие совпавших пакетов SHALL NOT требоваться.

#### Scenario: Scan boundaries
- **WHEN** есть example.go, example_test.go, скрытый каталог и symlink на внешний каталог
- **THEN** только обычный нескрытый нетестовый исходник входит в source-проверку

#### Scenario: Multiple roots
- **WHEN** for содержит `internal/services/*` и `internal/jobs/*`
- **THEN** каждый совпавший пакет становится отдельной базой применения правила

### Requirement: Selected-region coverage

Rules.for SHALL выбирать только файлы непосредственно совпавших пакетов без неявного захвата подпакетов. Подпакеты SHALL требовать отдельного совпадения, например **. Layout SHALL NOT расширять выбранный набор пакетов. Файлы вне выбранных пакетов SHALL не получать fs-coverage. Внутри выбранного пакета с layout SHALL действовать полное покрытие layout-путями.

#### Scenario: File-only selection
- **WHEN** rules.for выбирает `internal/example/example.go`
- **THEN** lint возвращает ошибку selector, а не проверяет отдельный файл

#### Scenario: Unselected source
- **WHEN** Go-файл находится вне всех выбранных пакетов rules
- **THEN** source-проверки не выдают для него fs-coverage и не проверяют его декларации

#### Scenario: Exact package does not select descendants
- **WHEN** rules.for содержит internal/service, а исходники есть в internal/service и internal/service/nested
- **THEN** правило применяется только к первому пакету

#### Scenario: Recursive package glob
- **WHEN** rules.for содержит internal/service/**
- **THEN** правило применяется к service и каждому совпавшему подпакету с отдельной базой layout

#### Scenario: Layout cannot reselect another package
- **WHEN** rules.for выбирает только internal/service, а layout содержит nested/run.go
- **THEN** layout не включает пакет internal/service/nested в проверяемый набор

### Requirement: Local exclusions

Exclude SHALL вычисляться относительно каждого выбранного пакета rules и относительно текущей базы layout. Совпадение с каталогом SHALL исключать его поддерево из данного применения. Exclude SHALL NOT отменять другие независимые правила. Исключения родительской ветки SHALL сохраняться при спуске в её layout. Exclude SHALL сохранять возможность исключать отдельные файлы.

#### Scenario: Directory-local exclusion
- **WHEN** for выбирает mail и billing, а exclude содержит generated.go
- **THEN** файл generated.go исключается отдельно относительно каждого выбранного пакета

#### Scenario: Explicit file exclusion
- **WHEN** for выбирает пакет internal/mail, а exclude содержит service.go
- **THEN** это применение правила не проверяет service.go

#### Scenario: Independent overlapping rule
- **WHEN** одно правило исключает файл, а другое независимо выбирает его пакет без exclude
- **THEN** второе правило продолжает проверку файла

### Requirement: All matching rules and overlap warnings

Различные применимые правила SHALL проверяться независимо, без объединения разрешений или приоритета по порядку. Несколько совпадений SHALL давать rule-overlap уровня warning на реальном проверяемом файле с адресами правил. Несколько шаблонов одного for SHALL считаться одним правилом. Потенциальное пересечение без реального файла SHALL NOT быть ошибкой.

#### Scenario: Two policies for one file
- **WHEN** run.go совпал с `run*.go` и отдельным `run.go`
- **THEN** выводится overlap warning и выполняются обе политики
- **AND** нарушение любой политики остаётся ошибкой

#### Scenario: Same rule matched twice
- **WHEN** два элемента одного for совпали с файлом
- **THEN** правило выполняется один раз, без overlap warning из-за этих двух элементов

#### Scenario: No existing overlap
- **WHEN** шаблоны потенциально пересекаются, но общего проверяемого файла нет
- **THEN** предупреждение или отказ загрузки не возникают

### Requirement: Local star fallback

Точный элемент `*` в for SHALL быть fallback среди соседних правил текущего уровня для данного пути. Любое применимое обычное совпадение SHALL отключать fallback этого уровня. Без обычных совпадений SHALL применяться все подходящие fallback-правила. `*.go` и `**` SHALL NOT считаться fallback. Исключённое применение SHALL не подавлять fallback.

#### Scenario: Specific path suppresses star
- **WHEN** package.go подходит под обычное правило и под `*`
- **THEN** проверяется только обычное правило

#### Scenario: Ordinary globs have no specificity ordering
- **WHEN** файл совпадает с `*.go` и `package.go`
- **THEN** проверяются оба правила, независимо от относительной специфичности

#### Scenario: Multiple fallbacks
- **WHEN** обычных совпадений нет, но есть два подходящих fallback-правила
- **THEN** применяются оба и возникает overlap warning

#### Scenario: Nested star remains reachable
- **WHEN** родительский `*` выбирает каталог, а его дочерний layout имеет конкретное файловое правило
- **THEN** дочернее совпадение не отключает уже выбранную родительскую ветку

#### Scenario: Excluded specific rule
- **WHEN** единственное обычное совпадение исключено его exclude, а подходящий fallback не исключён
- **THEN** применяется fallback

### Requirement: Package-only root selectors

Rules.for и ast.for SHALL отклонять явные пути файлов и файловые .go-шаблоны с адресом selector. Широкие пакетные glob SHALL сопоставляться только с каталогами пакетов, а не с файлами. Каталог без собственных Go-исходников SHALL не становиться пакетом лишь из-за наличия подпакетов. Layout.for SHALL сохранять выбор файлов и каталогов без этого ограничения.

#### Scenario: File glob
- **WHEN** rules.for или ast.for содержит internal/service/*.go
- **THEN** selector отклоняется вместо пустого успешного результата

#### Scenario: Broad wildcard is not a file selector
- **WHEN** for содержит internal/** и в дереве присутствуют .go-файлы
- **THEN** совпадения вычисляются по путям пакетов, без ошибок за попадание файлов под широкий glob

#### Scenario: Existing non-Go file
- **WHEN** верхний selector явно указывает существующий README.md
- **THEN** lint возвращает ошибку выбора файла вместо пакета

#### Scenario: File layout stays valid
- **WHEN** layout.for содержит package.go, *.go или каталоговую ветку
- **THEN** существующая семантика файлового layout сохраняется

#### Scenario: Container directory
- **WHEN** internal/services не содержит собственных Go-файлов, но содержит пакеты mail и billing
- **THEN** точный selector internal/services не выбирает их неявно; для них требуется internal/services/* или **
