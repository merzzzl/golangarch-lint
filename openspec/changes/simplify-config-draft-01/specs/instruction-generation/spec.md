## MODIFIED Requirements

### Requirement: Configuration-only generation

Docs SHALL загружать и валидировать новый конфиг, затем генерировать Markdown без сканирования исходников или анализа их соответствия. Наличие go.mod SHALL оставаться обязательным для `${root}`. Cyclic alias, неизвестное поле и неверная версия SHALL одинаково отклоняться lint и docs.

#### Scenario: Non-compiling project
- **WHEN** конфигурация корректна, но исходники не компилируются или имеют синтаксическую ошибку
- **THEN** docs может генерировать инструкции без разбора исходников

#### Scenario: Invalid shared configuration
- **WHEN** версия числовая или layout alias циклический
- **THEN** docs завершается ошибкой конфигурации, как lint

### Requirement: Fixed output artifact

Docs SHALL создавать или заменять GOLANGARCH.md в корне, передавая mode 0600. Успех SHALL сопровождаться целевым путём в stdout и кодом 0, ошибка записи — stderr и кодом 2. YAML-конфигурация SHALL NOT изменяться.

#### Scenario: Regeneration
- **WHEN** файл GOLANGARCH.md уже существует
- **THEN** docs заменяет его инструкциями из текущего конфига

### Requirement: General and per-rule instructions

Генератор SHALL описывать for-массивы, локальную базу exclude, вложенные layout, deny-by-default декларации, полные имена методов, prefixes, imports и fallback/overlap. Вывод SHALL NOT обещать signatures, call-target analysis, обязательные файлы или binding modes. Порядок правил и адреса SHALL позволять сопоставить инструкции с YAML.

#### Scenario: Nested template
- **WHEN** правило использует переиспользуемый вложенный layout
- **THEN** инструкции объясняют относительные пути и запрет неперечисленных деклараций

#### Scenario: Overlap and fallback
- **WHEN** рядом с обычными шаблонами есть точный *
- **THEN** инструкции объясняют fallback, а не приоритет последней строки

#### Scenario: Abstract filename prefix
- **WHEN** шаблон содержит `${public_prefix}.*`
- **THEN** docs объясняет связь receiver с именем файла, не требуя конкретного существующего файла

#### Scenario: Restrictive imports rule
- **WHEN** правило содержит imports []
- **THEN** инструкции разрешают только standard-library imports и не обещают проверку call targets

#### Scenario: Single declaration mode
- **WHEN** старый конфиг запрашивает binding false
- **THEN** docs отклоняет конфиг вместо генерации инструкции об удалённом single-declaration режиме

### Requirement: Equivalent forms produce equivalent instructions

Эквивалентные imports-формы и inline/alias layout SHALL давать эквивалентные инструкции. Генератор SHALL работать с разобранным конфигом, а не с исходным написанием YAML. Инструкции SHALL не считаться доказательством соблюдения правил проектом.

#### Scenario: Imports shorthand equivalence
- **WHEN** сравниваются imports [] и imports {allow: []} при одинаковых остальных данных
- **THEN** инструкции совпадают

#### Scenario: Alias equivalence
- **WHEN** inline layout заменён alias с тем же содержимым
- **THEN** смысл и ограничения инструкций не меняются
