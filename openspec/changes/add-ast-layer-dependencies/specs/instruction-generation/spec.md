## MODIFIED Requirements

### Requirement: Configuration-only generation

Docs SHALL загружать и валидировать новый конфиг, затем генерировать Markdown без сканирования исходников или анализа их соответствия, включая ast. Наличие go.mod SHALL оставаться обязательным для ${root}. Cyclic alias, неизвестное поле и неверная версия SHALL одинаково отклоняться lint и docs. Проверка фактических совпадений selectors SHALL выполняться только lint.

#### Scenario: Non-compiling project
- **WHEN** конфигурация с ast корректна, но исходники не компилируются или имеют синтаксическую ошибку
- **THEN** docs генерирует инструкции без разбора исходников и загрузки пакетов

#### Scenario: Invalid shared configuration
- **WHEN** версия числовая или layout alias циклический
- **THEN** docs завершается ошибкой конфигурации, как lint

### Requirement: General and per-rule instructions

Генератор SHALL описывать пакетные for, локальный exclude, вложенный файловый layout, deny-by-default декларации, имена методов, prefixes, imports и fallback/overlap. При ast SHALL описываться слои, depends, внутрипакетное исключение, self-dependency, предупреждения и формат подсказки. Вывод SHALL NOT обещать signatures, обязательные файлы или binding. Порядок и адреса SHALL связывать инструкции с YAML.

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
- **WHEN** правило содержит imports []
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
