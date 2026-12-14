## MODIFIED Requirements

### Requirement: Versioned strict YAML configuration

Конфигурация SHALL быть одним YAML-документом с обязательным `version` строкового YAML-типа и точным значением `"draft-01"`, списком `rules` и необязательным mapping `layouts`. Числовые версии, другие строки, неизвестные поля и несколько документов SHALL отклоняться без миграции. Пустой список правил SHALL допускаться.

#### Scenario: Current schema
- **WHEN** указан `version: "draft-01"` и корректные новые правила
- **THEN** конфигурация принимается

#### Scenario: Numeric and legacy versions
- **WHEN** указано `version: 1`, `version: 2`, `version: "1"`, `version: "2"` или версия отсутствует
- **THEN** загрузка завершается ошибкой конфигурации без coercion числа в строку

#### Scenario: Release identifier is the schema version
- **WHEN** указано `version: "draft-01"`
- **THEN** версия принимается без преобразования в числовую версию

#### Scenario: Additional YAML document
- **WHEN** переданы два YAML-документа
- **THEN** конфигурация отклоняется

#### Scenario: Obsolete independent calls policy
- **WHEN** конфигурация содержит calls либо старое поле scope, declarations, signatures, directories, binding, filenames, struct или interface
- **THEN** неизвестное поле отклоняется

#### Scenario: Minimal valid configuration
- **WHEN** документ содержит только `version: "draft-01"` и `rules: []`
- **THEN** конфигурация принимается

### Requirement: Shared glob semantics

Сопоставление SHALL использовать `/` и Go `path.Match` внутри сегмента: `*`, `?`, классы и отрицание `[^...]`. Отдельный `**` SHALL означать ноль или более сегментов. Эта грамматика SHALL применяться к for, exclude, imports и именам деклараций. Точный `*` SHALL иметь fallback-семантику только в for.

#### Scenario: One-level and recursive matching
- **WHEN** проверяются `models/*` и `models/**`
- **THEN** первый шаблон покрывает один уровень, второй — также models и произвольную глубину

#### Scenario: Go negative class
- **WHEN** имя сопоставляется с `[^a-z]*`
- **THEN** отрицание интерпретируется по Go-правилам, без Unix-переинтерпретации `[!...]`

#### Scenario: No extended shell language
- **WHEN** шаблон содержит brace-выражение или extglob-конструкцию
- **THEN** они не получают специальной shell-семантики

### Requirement: Filter mappings and list shortcuts

Только imports SHALL сохранять mapping allow/deny и сокращённый список allow. Deny SHALL иметь приоритет; отсутствие allow SHALL не ограничивать зависимости кроме deny. Списки types, vars, consts, funcs SHALL содержать только разрешённые glob-имена, без exported/unexported и без allow/deny mappings.

#### Scenario: Import shortcuts
- **WHEN** сравниваются `imports: []` и `imports: {allow: []}`
- **THEN** обе формы имеют одинаковое значение

#### Scenario: Removed visibility mapping
- **WHEN** layout содержит `vars: {exported: ["*"]}`
- **THEN** конфигурация отклоняется

#### Scenario: Declaration shorthand
- **WHEN** layout содержит vars []
- **THEN** все переменные пакета запрещены единым списком

#### Scenario: Deny takes priority
- **WHEN** imports allow разрешает пакет, но imports deny тоже с ним совпадает
- **THEN** импорт запрещён

## ADDED Requirements

### Requirement: Optional independent policies

Верхнеуровневое правило SHALL содержать for, необязательные exclude, imports, layout. Отсутствующий layout SHALL оставлять только import-политику без ограничений деклараций и размещения. Заданный layout SHALL задавать разрешённую структуру. Import-проверки SHALL выполняться независимо от layout-нарушений.

#### Scenario: Imports-only rule
- **WHEN** правило имеет for и imports, но не layout
- **THEN** выбранные исходники проверяются на импорты без запрета их деклараций

#### Scenario: Empty layout
- **WHEN** правило содержит layout []
- **THEN** проверяемые Go-файлы внутри выбранной области не имеют разрешённого layout-пути

### Requirement: Root module placeholders

Загрузка SHALL читать module path из корневого go.mod и подставлять `${root}` в imports allow/deny после разбора YAML. `${root}` SHALL NOT означать filesystem root. `$module` SHALL отклоняться как неподдерживаемая старая подстановка. Отсутствие go.mod или module path SHALL быть ошибкой загрузки.

#### Scenario: Root package tree
- **WHEN** module path равен example.com/app, а imports содержит `${root}/internal/models/**`
- **THEN** разрешаются import paths models и его подпакетов

#### Scenario: Obsolete placeholder
- **WHEN** конфигурация содержит `$module/internal/dto` в imports
- **THEN** загрузка требует заменить его на `${root}`, без автоматической совместимости

### Requirement: Array selectors and strict local nodes

Каждый for SHALL быть непустым массивом непустых glob-строк. Exclude SHALL быть массивом. Невалидные glob, абсолютные filesystem-селекторы и выходы через `..` SHALL отклоняться. Layout-узел SHALL быть либо каталоговой веткой с layout, либо файловым листом с types/vars/consts/funcs, без смешивания ветки и деклараций.

#### Scenario: Invalid selector shape
- **WHEN** for отсутствует, равен `[]` либо передан строкой вместо массива
- **THEN** валидация завершается ошибкой с адресом правила

#### Scenario: Mixed branch and declarations
- **WHEN** один layout-узел одновременно содержит вложенный layout и непустой funcs
- **THEN** конфигурация отклоняется как неоднозначная

### Requirement: Reusable acyclic YAML layouts

Layouts SHALL хранить именованные списки layout-узлов, переиспользуемые обычными YAML anchors/aliases. Нециклические вложения и повторное применение SHALL поддерживаться. Циклические aliases SHALL отклоняться стандартным YAML-декодированием с сохранением сообщения библиотеки; собственного исполнения рекурсивных ссылок SHALL NOT быть.

#### Scenario: Same anchor in two rules
- **WHEN** два правила используют один layout alias
- **THEN** оба получают одинаковую структуру с независимыми базами путей

#### Scenario: Self-referencing or indirect cyclic alias
- **WHEN** YAML содержит циклическую alias-ссылку
- **THEN** загрузка возвращает ошибку библиотеки без зависания или собственного рекурсивного обходчика

## REMOVED Requirements

### Requirement: Independent optional check blocks
**Reason**: Старые scope/check blocks заменены for и независимыми imports/layout policies.
**Migration**: Использовать новую структуру без автоматического переноса.

### Requirement: Module substitution on project loading
**Reason**: Текстовая подстановка $module до YAML parsing удалена.
**Migration**: Использовать `${root}` в imports allow/deny.

### Requirement: Required scope and glob validation
**Reason**: Scope и консервативный запрет пересечений заменены array for и проверкой реальных совпадений.
**Migration**: Совместимости нет; конфигурацию переписывают вручную под строковую версию `"draft-01"`.

### Requirement: Binding and signature configuration forms
**Reason**: Binding и signatures удалены; декларации описываются непосредственно в layout.
**Migration**: Использовать списки имён и квалифицированные имена методов в новом layout.
