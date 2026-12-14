# dependencies specification

## Purpose

Описать source-only разрешения import paths, закрытый default, безусловное разрешение стандартных импортов и независимость от typed AST-политики слоёв.

## Requirements

### Requirement: Unified dependency permissions

Imports SHALL проверять только исходные import paths выбранных Go-файлов. Standard-library imports SHALL всегда разрешаться. Остальные импорты SHALL требовать совпадения с явно перечисленным glob. Отсутствующий, пустой, null и [] imports SHALL запрещать все нестандартные импорты. Allow/deny, unrestricted-режим и запрет stdlib SHALL NOT поддерживаться. Imports SHALL NOT определять call targets; ast остаётся независимым.

#### Scenario: Explicitly empty imports
- **WHEN** указано imports []
- **THEN** стандартные импорты разрешены, остальные запрещены

#### Scenario: Denied standard library
- **WHEN** для запрета os передано imports с deny
- **THEN** конфигурация отклоняется как неподдерживаемая форма; валидная imports-политика не запрещает os

#### Scenario: No implementation-target restriction
- **WHEN** код импортирует разрешённый контракт и вызывает интерфейс с реализацией из другого пакета
- **THEN** imports сам не определяет пакет реализации и не выдаёт call-denied; отдельная ast-политика продолжает работать независимо

#### Scenario: Types-only dependency has no separate call ban
- **WHEN** пакет разрешён ради его типов и код вызывает его функцию
- **THEN** imports-проверка не запрещает вызов и не создаёт отдельную call-политику

#### Scenario: Missing and null imports
- **WHEN** правило имеет for и imports отсутствует, пуст или равен null
- **THEN** импорт fmt разрешён, а не перечисленный example.com/driver получает import-denied

#### Scenario: Nonempty list keeps standard library
- **WHEN** imports содержит только example.com/driver, а файл импортирует fmt, driver и example.com/other
- **THEN** fmt и driver разрешены, other запрещён

#### Scenario: Exact and recursive permissions
- **WHEN** imports содержит `${root}/internal/models/**`
- **THEN** пакет models и его подпакеты разрешаются после подстановки module path; остальные нестандартные пакеты требуют своих совпадений

#### Scenario: Independent restrictions
- **WHEN** два root-правила проверяют пакет и только одно разрешает нестандартный импорт
- **THEN** второе правило выдаёт import-denied; разрешения не объединяются

### Requirement: Standard-library classification heuristic

При проверке зависимостей пакет SHALL считаться стандартным, если первый сегмент import path не содержит точки. Это SHALL оставаться существующей эвристикой строки пути, а не проверкой принадлежности реальному каталогу Go standard library.

#### Scenario: Domainless module path
- **WHEN** проект импортирует company/internal/store
- **THEN** существующая эвристика классифицирует этот путь как standard-library default
- **AND** deny-механизм не существует; ограничение эвристики документируется явно

### Requirement: Source import checking

Каждый импорт выбранного и не исключённого файла SHALL проверяться по распакованному import path, независимо от alias, dot или blank import. Запрещённый импорт SHALL давать import-denied с позицией import spec. При нескольких применимых политиках SHALL учитываться результат каждой, а не объединение allow-списков.

#### Scenario: Blank import
- **WHEN** `_ "example.com/driver"` не разрешён политикой
- **THEN** возникает import-denied без необходимости искать вызов

#### Scenario: File selector does not widen to package
- **WHEN** верхний for указывает один Go-файл вместо каталога пакета
- **THEN** selector отклоняется без расширения выбора на импорты всего пакета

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
