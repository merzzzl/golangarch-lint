## MODIFIED Requirements

### Requirement: Supported commands and arguments

CLI SHALL поддерживать только lint и docs с необязательным root по умолчанию "." и флагом -config. Lint SHALL поддерживать -format text|json, по умолчанию text. Корень SHALL становиться абсолютным; flags SHALL предшествовать единственному позиционному root. Команда migrate и флаг -output SHALL не поддерживаться.

#### Scenario: Lint with default root
- **WHEN** запускается golangarch-lint lint
- **THEN** проверяется текущий каталог

#### Scenario: Invalid invocation
- **WHEN** команда неизвестна, positional root больше одного или формат неверен
- **THEN** CLI выводит ошибку в stderr и завершается с кодом 2

#### Scenario: Removed migration surface
- **WHEN** запускается migrate либо передаётся -output
- **THEN** CLI возвращает ошибку аргументов с кодом 2

### Requirement: Configuration discovery and path resolution

Lint и docs SHALL выбирать явный -config либо первый существующий .golangarch.yml, затем .golangarch.yaml в корне. Относительный -config SHALL разрешаться относительно рабочего каталога. Загрузка SHALL принимать только строковую версию "draft-01".

#### Scenario: Both default configurations exist
- **WHEN** оба стандартных файла существуют и -config отсутствует
- **THEN** используется .golangarch.yml

#### Scenario: Missing default configuration
- **WHEN** ни одного стандартного файла нет и -config отсутствует
- **THEN** CLI возвращает config error в stderr с кодом 2

### Requirement: Diagnostic ordering and severity

CLI SHALL сортировать нарушения по path, pos, check, message. Severity warning SHALL учитываться в warning_count, прочие SHALL нормализоваться в error и count. Rule-overlap SHALL быть warning. Удалённые layout-scattered и call-unresolved SHALL не выдаваться. JSON-поля и текстовый формат SHALL сохраняться.

#### Scenario: Warning-only overlap
- **WHEN** файл проходит все совпавшие политики, но имеет overlap warning
- **THEN** count равен 0, warning_count положителен и exit code равен 0

#### Scenario: Overlap and violation
- **WHEN** хотя бы одна из совпавших политик нарушена
- **THEN** отчёт содержит warning и error, exit code равен 1

#### Scenario: Multiple findings
- **WHEN** проверки добавили diagnostics в произвольном порядке
- **THEN** итоговый отчёт сортируется по path, pos, check, message и считает errors отдельно от warnings

### Requirement: Exit codes and operational errors

CLI SHALL сохранять коды 0 без архитектурных ошибок, 1 с архитектурными ошибками, 2 при ошибках аргументов, конфигурации, filesystem, синтаксиса или записи. Предупреждения SHALL NOT приводить к коду 1. При операционной ошибке SHALL выводиться stderr без обычного отчёта.

#### Scenario: Warnings only
- **WHEN** отчёт содержит только warnings
- **THEN** CLI завершается с кодом 0

#### Scenario: Architecture violation
- **WHEN** есть хотя бы одна error-диагностика
- **THEN** CLI выводит отчёт и завершается с кодом 1

#### Scenario: Project loading fails
- **WHEN** выбранный исходник нельзя прочитать или разобрать
- **THEN** CLI завершается с кодом 2 без Go package compilation

## ADDED Requirements

### Requirement: Draft release identification

Документация публикации SHALL обозначать релиз и единственную допустимую версию конфигурации как draft-01. Инструкции SHALL NOT обещать совместимость или автоматическую миграцию старых конфигураций.

#### Scenario: Release instructions
- **WHEN** пользователь читает инструкции draft-01
- **THEN** примеры содержат `version: "draft-01"` и предупреждение о ручной замене старого конфига
