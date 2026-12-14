## ADDED Requirements

### Requirement: Filesystem selection boundaries

Сканирование SHALL сохранять root-relative пути с `/` и учитывать нескрытые нетестовые `.go`-файлы. Скрытые каталоги SHALL не обходиться, symlink-каталоги SHALL не разыменовываться. For верхнего уровня SHALL сопоставляться относительно корня проекта; вложенный for — относительно выбранного родительского каталога. Наличие файлов SHALL NOT требоваться.

#### Scenario: Scan boundaries
- **WHEN** есть example.go, example_test.go, скрытый каталог и symlink на внешний каталог
- **THEN** только обычный нескрытый нетестовый исходник входит в проверку

#### Scenario: Multiple roots
- **WHEN** for содержит `internal/services/*` и `internal/jobs/*`
- **THEN** каждый совпавший каталог становится отдельной базой применения правила

### Requirement: Selected-region coverage

Старое требование отдельного directory scope SHALL NOT применяться. Явный файловый for SHALL быть достаточен для проверки файла. Файлы вне всех выбранных областей SHALL не получать fs-coverage. Внутри области с layout SHALL действовать полное покрытие layout-путями.

#### Scenario: File-only selection
- **WHEN** for выбирает только `internal/example/example.go`
- **THEN** файл проверяется без требования правила его каталога

#### Scenario: Unselected source
- **WHEN** Go-файл находится вне всех выбранных областей
- **THEN** линтер не выдаёт для него fs-coverage и не проверяет его декларации

### Requirement: Local exclusions

Exclude SHALL вычисляться относительно каждого каталога, выбранного for; для выбранного файла базой SHALL быть его родитель. Совпадение с каталогом SHALL исключать его поддерево из данного применения правила. Exclude SHALL NOT отменять другие независимые правила. Исключения родительской ветки SHALL сохраняться при спуске в её layout.

#### Scenario: Directory-local exclusion
- **WHEN** for выбирает mail и billing, а exclude содержит `generated/**`
- **THEN** generated-поддерево исключается отдельно относительно каждого выбранного каталога

#### Scenario: Explicit file exclusion
- **WHEN** for выбирает `internal/mail/service.go`, а exclude содержит `service.go`
- **THEN** это применение правила не проверяет файл

#### Scenario: Independent overlapping rule
- **WHEN** одно правило исключает файл, а другое независимо выбирает его без exclude
- **THEN** второе правило продолжает проверку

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

## REMOVED Requirements

### Requirement: Root-relative filesystem scan
**Reason**: Новый for работает с локальными базами вместо старого directory scope.
**Migration**: Использовать filesystem selection boundaries и вложенный for.

### Requirement: Directory coverage
**Reason**: Глобальное fs-coverage и обязательное directory rule удалены.
**Migration**: Полнота проверяется layout только внутри выбранных областей.

### Requirement: Effective file rules replace directory rules
**Reason**: Скрытая замена directory rules удалена; все совпавшие политики выполняются независимо с отдельным fallback `*`.
**Migration**: Переписать исключения явно в for/exclude и layout.

### Requirement: Rule-local ignores
**Reason**: Root-relative scope.ignore заменён локальным exclude, применяемым до проверки исходников.
**Migration**: Пересчитать пути исключений относительно каждого выбранного каталога; автоматического переноса нет.
