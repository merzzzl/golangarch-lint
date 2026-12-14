## MODIFIED Requirements

### Requirement: Self-contained validation reference

Начало документа SHALL подробно объяснять язык и алгоритм проверки, не требуя читать git/source для понимания контракта. Справочник SHALL отличать formatting YAML, source-проверки и typed ast; описывать defaults, исключения и ограничения, а не только перечислять поля. Неподдерживаемые гарантии и генерация YAML-баннера SHALL NOT обещаться.

#### Scenario: Formatting reference
- **WHEN** агент читает начальный справочник
- **THEN** он узнаёт отступ 2, single-quoted значения, flow scalar lists, block непустой imports/structural lists, сохранение всех ключей/missing/null/[] и порядок --format/--docs/--lint без добавления служебного YAML-баннера

#### Scenario: Scope and matching reference
- **WHEN** агент читает правила selection
- **THEN** объясняются package-only roots, явная рекурсия **, относительные layout/exclude, skipped files, все совпавшие политики, overlap warnings и sibling-local fallback

#### Scenario: Declarations and aliases reference
- **WHEN** агент читает правила деклараций
- **THEN** объясняются закрытые defaults, отличие отсутствующего layout от [], top-level declarations, Receiver.Method, prefix expansion, полнострочное glob-сопоставление и YAML merge без объединения списков

#### Scenario: Imports and AST reference
- **WHEN** агент читает правила зависимостей
- **THEN** объясняются list-only imports/std-library исключение и пределы классификации, независимость AST, границы сборки, immediate targets, unknown warnings и доверенные локальные hints

## ADDED Requirements

### Requirement: Current-schema instruction language

Пользовательские инструкции SHALL описывать только текущие version/layouts/rules/for/exclude/layout/types/vars/consts/funcs/imports/ast/name/depends и действующие CLI actions. Они SHALL NOT содержать инструкции миграции, примеры снятых форматов или ссылки на удалённые рабочие документы.

#### Scenario: Current generated guide
- **WHEN** --docs генерирует инструкции для текущей конфигурации
- **THEN** справочник объясняет действующие поля и действия, сохраняет DO NOT EDIT для Markdown и не предлагает несуществующие команды или формат конфигурации
