# configuration specification

## Purpose

Определить строгий разбор текущей схемы draft-01, пакетные selectors, вложенный layout, import-списки, AST-слои и module placeholders без изменения эффективных разрешений.

## Requirements

### Requirement: Versioned strict YAML configuration

Конфигурация SHALL быть одним YAML-документом с обязательным version строкового YAML-типа и точным значением "draft-01", списком rules, необязательным mapping layouts и необязательным списком ast. Числовые версии, другие строки, неизвестные поля и несколько документов SHALL отклоняться без миграции. Пустые списки rules и ast SHALL допускаться.

#### Scenario: Current schema
- **WHEN** указан `version: "draft-01"` и корректные правила
- **THEN** конфигурация принимается

#### Scenario: Numeric and legacy versions
- **WHEN** указано `version: 1`, `version: 2`, `version: "1"`, `version: "2"` или версия отсутствует
- **THEN** загрузка завершается ошибкой конфигурации без coercion числа в строку

#### Scenario: Release identifier is the schema version
- **WHEN** указан блок ast с `version: "draft-01"`
- **THEN** версия принимается без преобразования в числовую версию

#### Scenario: Additional YAML document
- **WHEN** переданы два YAML-документа
- **THEN** конфигурация отклоняется

#### Scenario: Obsolete independent calls policy
- **WHEN** конфигурация содержит calls либо старое поле scope, declarations, signatures, directories, binding, filenames, struct или interface
- **THEN** неизвестное поле отклоняется

#### Scenario: Minimal valid configuration
- **WHEN** документ содержит только `version: "draft-01"` и `rules: []`
- **THEN** конфигурация принимается без включения AST-анализа

### Requirement: Shared glob semantics

Сопоставление SHALL использовать / и Go path.Match внутри сегмента: *, ?, классы и отрицание [^...]. Отдельный ** SHALL означать ноль или более сегментов. Эта грамматика SHALL применяться к for, exclude, imports и именам деклараций. Точный * SHALL иметь fallback-семантику в rules/layout.for; ast.for SHALL сопоставляться как обычный пакетный glob без приоритета слоёв.

#### Scenario: One-level and recursive matching
- **WHEN** проверяются `models/*` и `models/**`
- **THEN** первый шаблон покрывает один уровень, второй — также models и произвольную глубину

#### Scenario: Go negative class
- **WHEN** имя сопоставляется с `[^a-z]*`
- **THEN** отрицание интерпретируется по Go-правилам, без Unix-переинтерпретации `[!...]`

#### Scenario: No extended shell language
- **WHEN** шаблон содержит brace-выражение или extglob-конструкцию
- **THEN** они не получают специальной shell-семантики

#### Scenario: AST overlap has no fallback escape
- **WHEN** один пакет одновременно совпал с for двух слоёв, в том числе с точным *
- **THEN** неоднозначная принадлежность отклоняется, а не разрешается порядком правил

### Requirement: Filter mappings and list shortcuts

Imports SHALL принимать только массив непустых glob-строк. Mappings, включая allow, deny и {}, SHALL отклоняться. Отсутствующее поле, пустое YAML-значение, null и [] SHALL означать пустой список разрешений, не unrestricted-режим. Списки types, vars, consts, funcs SHALL по-прежнему содержать только разрешённые glob-имена без visibility/allow/deny mappings.

#### Scenario: Import shortcuts
- **WHEN** сравниваются imports со списком и imports с mapping allow
- **THEN** список принимается, mapping отклоняется без режима совместимости

#### Scenario: Removed visibility mapping
- **WHEN** layout содержит vars с mapping exported
- **THEN** конфигурация отклоняется

#### Scenario: Declaration shorthand
- **WHEN** layout содержит vars []
- **THEN** все переменные пакета запрещены единым списком

#### Scenario: Deny takes priority
- **WHEN** imports содержит одновременно allow и deny
- **THEN** конфигурация отклоняется; ни порядок, ни приоритет deny не вычисляются

#### Scenario: Equivalent empty forms
- **WHEN** поле imports отсутствует, записано как `imports:`, `imports: null` или `imports: []`
- **THEN** все четыре формы принимаются и дают пустой список разрешений

#### Scenario: Invalid list members
- **WHEN** imports содержит число, null-элемент, пустую строку или невалидный glob
- **THEN** конфигурация отклоняется с адресом rules[i].imports

#### Scenario: Invalid mapping and scalar
- **WHEN** imports задан как {}, mapping allow/deny, строка, число или bool
- **THEN** конфигурация отклоняется вместо автоматического преобразования в список

### Requirement: Optional independent policies

Верхнеуровневое правило SHALL содержать for, необязательные exclude, imports, layout. Отсутствующий layout SHALL оставлять только import-политику без ограничений деклараций и размещения. Заданный layout SHALL задавать разрешённую структуру. Import-проверки SHALL выполняться независимо от layout-нарушений.

#### Scenario: Imports-only rule
- **WHEN** правило имеет for и imports, но не layout
- **THEN** выбранные исходники проверяются на импорты без запрета их деклараций

#### Scenario: Empty layout
- **WHEN** правило содержит layout []
- **THEN** проверяемые Go-файлы внутри выбранной области не имеют разрешённого layout-пути

### Requirement: Root module placeholders

Загрузка SHALL читать module path из корневого go.mod и подставлять ${root} в элементы imports после разбора YAML. ${root} SHALL NOT означать filesystem root. $module SHALL отклоняться как неподдерживаемая старая подстановка. Отсутствие go.mod или module path SHALL быть ошибкой загрузки.

#### Scenario: Root package tree
- **WHEN** module path равен example.com/app, а imports содержит `${root}/internal/models/**`
- **THEN** разрешаются import paths models и его подпакетов

#### Scenario: Obsolete placeholder
- **WHEN** конфигурация содержит `$module/internal/models` в imports
- **THEN** загрузка требует заменить его на ${root}, без автоматической совместимости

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

### Requirement: Strict AST rule fields

Каждое ast-правило SHALL принимать только name, for и depends. Name SHALL быть непустым уникальным идентификатором без wildcard. For SHALL быть непустым массивом непустых пакетных glob. Depends SHALL быть массивом непустых точных имён объявленных слоёв; ссылки вперёд и на собственное имя SHALL допускаться.

#### Scenario: Forward dependency
- **WHEN** первый слой зависит от слоя, объявленного ниже
- **THEN** конфигурация принимается независимо от порядка объявления

#### Scenario: Unknown spelling
- **WHEN** вместо depends написано dependes либо в ast-правило добавлен imports
- **THEN** строгий YAML-разбор отклоняет неизвестное поле

#### Scenario: Wrong value types
- **WHEN** ast задан mapping либо depends задан строкой
- **THEN** конфигурация отклоняется с понятной ошибкой формы

#### Scenario: No implicit unrestricted policy
- **WHEN** depends отсутствует или пуст
- **THEN** конфигурация принимается как запрет межпакетных зависимостей от именованных слоёв
