## MODIFIED Requirements

### Requirement: General and per-rule instructions

Генератор SHALL описывать пакетные for, локальный exclude, файловый layout, закрытые списки деклараций, имена методов, prefixes и fallback/overlap. Imports SHALL описываться только как список разрешённых нестандартных путей с безусловно разрешённой stdlib и закрытым default. При ast SHALL сохраняться описание слоёв, depends, self-dependency, предупреждений и подсказок. Порядок и адреса SHALL связывать инструкции с YAML.

#### Scenario: Nested template
- **WHEN** правило использует переиспользуемый вложенный layout
- **THEN** инструкции объясняют относительные пути и запрет неперечисленных деклараций

#### Scenario: Overlap and fallback
- **WHEN** в rules/layout рядом с обычными шаблонами есть точный *
- **THEN** инструкции объясняют fallback, а не приоритет последней строки

#### Scenario: Abstract filename prefix
- **WHEN** шаблон содержит `${public_prefix}.*`
- **THEN** docs объясняет связь receiver с именем файла, не требуя конкретного существующего файла

#### Scenario: Restrictive imports rule
- **WHEN** правило содержит imports [] либо imports отсутствует, пуст или равен null
- **THEN** инструкции разрешают только standard-library imports и не приписывают imports анализ call targets

#### Scenario: Single declaration mode
- **WHEN** старый конфиг запрашивает binding false
- **THEN** docs отклоняет конфиг вместо генерации инструкции об удалённом режиме

#### Scenario: AST layer instructions
- **WHEN** ast содержит A с depends [A, B]
- **THEN** инструкции разрешают межпакетные зависимости внутри A и из A в B и объясняют запрет остальных назначенных слоёв

#### Scenario: No AST guarantees without opt-in
- **WHEN** ast отсутствует
- **THEN** инструкции не обещают определения целей вызовов или проверки реализации интерфейсов

#### Scenario: Trusted hints are not allow overrides
- **WHEN** ast включён
- **THEN** инструкции показывают блок golangarch:ast depends с пояснением и точными package paths для одного следующего вызова и объясняют, что он не отменяет запреты depends

#### Scenario: Exact package selection
- **WHEN** for содержит internal/service без **
- **THEN** инструкции не обещают неявного включения подпакетов

#### Scenario: No deny or unrestricted documentation
- **WHEN** docs генерируется для валидного list-only конфига
- **THEN** инструкции не обещают deny/allow mappings, возможность запретить stdlib или разрешение любых нестандартных импортов при отсутствии imports

### Requirement: Equivalent forms produce equivalent instructions

Отсутствующий imports, пустое YAML-значение, null и [] SHALL давать одинаковые import-инструкции при одинаковых остальных настройках. Inline/alias layout SHALL сохранять эквивалентность. Генератор SHALL работать с разобранным конфигом и SHALL NOT считаться доказательством соблюдения правил проектом.

#### Scenario: Imports shorthand equivalence
- **WHEN** сравниваются отсутствующий imports, `imports:`, `imports: null` и `imports: []`
- **THEN** сгенерированные import-инструкции совпадают и разрешают только stdlib

#### Scenario: Alias equivalence
- **WHEN** inline layout заменён alias с тем же содержимым
- **THEN** смысл и ограничения инструкций не меняются

#### Scenario: Removed mapping equivalence
- **WHEN** docs получает imports с mapping allow или deny
- **THEN** конфигурация отклоняется вместо генерации эквивалентного list-представления
