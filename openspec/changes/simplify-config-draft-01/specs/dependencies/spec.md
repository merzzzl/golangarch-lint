## MODIFIED Requirements

### Requirement: Unified dependency permissions

Imports SHALL проверять только исходные import paths выбранных Go-файлов. Allow/deny и сокращённые списки SHALL сохраняться; deny SHALL иметь приоритет, отсутствие allow SHALL не ограничивать зависимости кроме deny. Standard-library default SHALL сохраняться даже при пустом allow. Анализ прямых или транзитивных целей вызовов SHALL NOT выполняться.

#### Scenario: Explicitly empty imports
- **WHEN** указано imports []
- **THEN** стандартные импорты разрешены, остальные требуют явного разрешения

#### Scenario: Denied standard library
- **WHEN** deny содержит os, а файл импортирует os
- **THEN** возникает import-denied независимо от standard-library default

#### Scenario: No implementation-target restriction
- **WHEN** код импортирует разрешённый контракт и вызывает интерфейс с реализацией из другого пакета
- **THEN** пакет реализации не определяется и call-denied не выдаётся

#### Scenario: Types-only dependency has no separate call ban
- **WHEN** пакет разрешён ради его типов и код вызывает его функцию
- **THEN** imports-проверка не запрещает вызов и не создаёт отдельную call-политику

### Requirement: Source import checking

Каждый импорт выбранного и не исключённого файла SHALL проверяться по распакованному import path, независимо от alias, dot или blank import. Запрещённый импорт SHALL давать import-denied с позицией import spec. При нескольких применимых политиках SHALL учитываться результат каждой, а не объединение allow-списков.

#### Scenario: Blank import
- **WHEN** `_ "example.com/driver"` не разрешён политикой
- **THEN** возникает import-denied без необходимости искать вызов

#### Scenario: File selector does not widen to package
- **WHEN** for выбирает один Go-файл пакета
- **THEN** imports других, не выбранных файлов не добавляются к его проверке

## ADDED Requirements

### Requirement: Source analysis boundaries

Import-проверка SHALL читать выбранные filesystem-исходники независимо от текущих build tags и доступности зависимостей. Она SHALL NOT требовать компиляции пакета или определения типов. Невалидный синтаксис выбранного исходника SHALL быть ошибкой чтения/разбора, а не import-denied.

#### Scenario: Missing dependency
- **WHEN** импорт разрешён политикой, но пакет не установлен и не может быть загружен
- **THEN** это само по себе не мешает архитектурной проверке

#### Scenario: Inactive platform file
- **WHEN** выбранный исходник исключён текущими build constraints и содержит запрещённый импорт
- **THEN** его импорт всё равно проверяется

### Requirement: Module-relative import trees

`${root}` SHALL обозначать module path. `${root}/internal/models/**` SHALL разрешать сам models и все его подпакеты; вариант с `/*` SHALL разрешать только один вложенный сегмент без самого models.

#### Scenario: Root and descendants
- **WHEN** разрешён `${root}/internal/models/**`
- **THEN** imports models, models/user и models/user/detail допускаются

#### Scenario: Single level is not recursive
- **WHEN** разрешён только `${root}/internal/models/*`
- **THEN** models/user допускается, models и models/user/detail не допускаются этим шаблоном

## REMOVED Requirements

### Requirement: Analysis scope and limits
**Reason**: Ограничения build-dependent call analysis больше не применяются.
**Migration**: Использовать source analysis boundaries без обнаружения реализаций.

### Requirement: Conditional SSA call analysis
**Reason**: Анализ исполнения исключён из минимального архитектурного ядра.
**Migration**: Совместимости нет; imports описывает только source imports.

### Requirement: Immediate dependency boundaries
**Reason**: Линтер больше не строит call graph и не проверяет call sites.
**Migration**: Не рассчитывать на проверку целей интерфейсных и функциональных вызовов.

### Requirement: Possible targets and unresolved calls
**Reason**: Определение возможных целей и call-unresolved удалены.
**Migration**: Эти диагностики отсутствуют в draft-01; import-denied остаётся.
