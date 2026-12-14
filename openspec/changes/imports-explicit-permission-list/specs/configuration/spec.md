## MODIFIED Requirements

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

### Requirement: Root module placeholders

Загрузка SHALL читать module path из корневого go.mod и подставлять ${root} в элементы imports после разбора YAML. ${root} SHALL NOT означать filesystem root. $module SHALL отклоняться как неподдерживаемая старая подстановка. Отсутствие go.mod или module path SHALL быть ошибкой загрузки.

#### Scenario: Root package tree
- **WHEN** module path равен example.com/app, а imports содержит `${root}/internal/models/**`
- **THEN** разрешаются import paths models и его подпакетов

#### Scenario: Obsolete placeholder
- **WHEN** конфигурация содержит `$module/internal/dto` в imports
- **THEN** загрузка требует заменить его на ${root}, без автоматической совместимости
