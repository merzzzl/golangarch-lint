# instruction-generation specification

## Purpose

Зафиксировать генерацию самодостаточных понятных человеку и AI-агенту инструкций по конфигурации без source-сканирования или проверки соответствия проекта.

## Requirements

### Requirement: Configuration-only generation

Действие --docs SHALL загружать и валидировать конфиг, затем генерировать Markdown без source-сканирования, анализа соответствия или загрузки типов, включая включённый ast. Go.mod SHALL оставаться обязательным для module-aware загрузки. Неверные версии, aliases и поля SHALL отклоняться как при lint. Фактические selector matches SHALL проверяться только lint.

#### Scenario: Non-compiling project
- **WHEN** конфигурация с ast корректна, но исходники не компилируются или имеют синтаксическую ошибку
- **THEN** --docs генерирует инструкции без разбора исходников и загрузки пакетов

#### Scenario: Invalid shared configuration
- **WHEN** версия числовая или layout alias циклический
- **THEN** --docs завершается ошибкой конфигурации, как --lint

### Requirement: Fixed output artifact

Действие --docs SHALL создавать или заменять GOLANGARCH.md в root с mode 0600, не изменяя YAML. Документ SHALL начинаться с аннотации DO NOT EDIT, объяснять автоматическую генерацию и давать актуальную команду регенерации через --docs. Успех SHALL содержать путь в stdout, ошибка записи SHALL давать код 2. Только отдельное --format SHALL изменять YAML.

#### Scenario: Regeneration
- **WHEN** файл GOLANGARCH.md уже существует
- **THEN** --docs заменяет его инструкциями из текущего конфига и не дублирует DO NOT EDIT

#### Scenario: Custom config guidance
- **WHEN** используется нестандартный --config
- **THEN** команда регенерации выбирает этот конфиг при запуске из корня проекта

### Requirement: General and per-rule instructions

Генератор SHALL описывать пакетные selectors, exclude, layout, декларации, методы, prefixes, glob, fallback/overlap и закрытые import-списки с всегда разрешённой stdlib. При ast SHALL сохраняться описание слоёв, depends, self-dependency, предупреждений и подсказок. Разделы SHALL следовать порядку политик и иметь понятные заголовки по пакетам/файлам/слоям вместо внутренних индексов.

#### Scenario: Nested template
- **WHEN** правило использует переиспользуемый вложенный layout
- **THEN** инструкции объясняют относительные пути и запрет неперечисленных деклараций

#### Scenario: Overlap and fallback
- **WHEN** в rules/layout рядом с обычными шаблонами есть точный *
- **THEN** инструкции объясняют fallback, а не приоритет последней строки

#### Scenario: Abstract filename prefix
- **WHEN** шаблон содержит `${public_prefix}.*`
- **THEN** документ объясняет связь receiver с именем файла, не требуя конкретного существующего файла

#### Scenario: Restrictive imports rule
- **WHEN** imports отсутствует, пуст, null или []
- **THEN** инструкции разрешают только stdlib и не приписывают imports анализ call targets

#### Scenario: Single declaration mode
- **WHEN** старый конфиг запрашивает binding false
- **THEN** --docs отклоняет конфиг вместо инструкции об удалённом режиме

#### Scenario: AST layer instructions
- **WHEN** ast содержит A с depends [A, B]
- **THEN** инструкции разрешают межпакетные зависимости внутри A и из A в B и объясняют запрет остальных назначенных слоёв

#### Scenario: No AST guarantees without opt-in
- **WHEN** ast отсутствует
- **THEN** инструкции не обещают определения целей вызовов или проверки реализаций интерфейсов

#### Scenario: Trusted hints are not allow overrides
- **WHEN** ast включён
- **THEN** документ показывает multiline golangarch:ast depends для одного вызова и объясняет, что подсказка не отменяет запреты depends

#### Scenario: Exact package selection
- **WHEN** for содержит internal/service без **
- **THEN** инструкции не обещают включения подпакетов

#### Scenario: No deny or unrestricted documentation
- **WHEN** --docs получает валидный list-only конфиг
- **THEN** документ не обещает allow/deny, запрет stdlib или разрешение всех импортов при отсутствии imports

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

### Requirement: Human-readable policy headings

Заголовки SHALL называть точный package либо packages matching glob, файлы как For files matching, каталоговые ветки как For directories matching, fallback как For other files/packages, AST-слои по name. Внутренние rules[i], layout[i], layouts[i] и ast[i] SHALL NOT становиться названиями или адресами разделов. Это SHALL NOT менять provenance CLI-диагностик.

#### Scenario: Exact package and file
- **WHEN** for выбирает internal/foo/bar и лист package.go
- **THEN** разделы называются Package internal/foo/bar и For files matching package.go, а не rules[0] и layout[0]

#### Scenario: Wildcard fallback
- **WHEN** файловый layout содержит точный *
- **THEN** заголовок For other files сопровождается объяснением локального fallback

#### Scenario: Multiple roots and named layer
- **WHEN** политика содержит несколько package patterns либо слой usecase
- **THEN** заголовок перечисляет понятные package patterns либо имя Layer usecase без конфигурационного индекса

### Requirement: Self-contained validation reference

Начало документа SHALL подробно объяснять язык и алгоритм проверки, не требуя читать git/source для понимания контракта. Справочник SHALL отличать formatting YAML, source-проверки и typed ast; описывать defaults, исключения и ограничения, а не только перечислять поля. Неподдерживаемые гарантии SHALL NOT обещаться.

#### Scenario: Formatting reference
- **WHEN** агент читает начальный справочник
- **THEN** он узнаёт отступ 2, single-quoted значения, flow scalar lists, block непустой imports/structural lists, сохранение всех ключей/missing/null/[], AI boilerplate и --format/--docs/--lint порядок

#### Scenario: Scope and matching reference
- **WHEN** агент читает правила selection
- **THEN** объясняются package-only roots, явная рекурсия **, относительные layout/exclude, skipped files, все совпавшие политики, overlap warnings и sibling-local fallback

#### Scenario: Declarations and aliases reference
- **WHEN** агент читает правила деклараций
- **THEN** объясняются закрытые defaults, отличие отсутствующего layout от [], top-level scope, Receiver.Method, prefix expansion, полнострочное glob-сопоставление и YAML merge без объединения списков

#### Scenario: Imports and AST reference
- **WHEN** агент читает правила зависимостей
- **THEN** объясняются list-only imports/std-library исключение и пределы классификации, независимость AST, границы сборки, immediate targets, unknown warnings и доверенные локальные hints

### Requirement: Markdown placeholder escaping

Плейсхолдеры с $ в обычном Markdown-тексте SHALL экранироваться обратной косой чертой без изменения отображаемого имени. В inline/fenced code SHALL сохраняться буквальный корректный синтаксис без добавления лишнего backslash. Экранирование SHALL быть идемпотентным и не портить копируемые YAML/Go/shell-примеры.

#### Scenario: Prose and code
- **WHEN** документ описывает ${public_prefix}, ${private_prefix} и ${root}
- **THEN** в обычном тексте используется escaped dollar, а в code-примерах сохраняются исходные placeholder strings
