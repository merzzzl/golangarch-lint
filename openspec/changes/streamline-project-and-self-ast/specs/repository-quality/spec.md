## Purpose

Обеспечить простой воспроизводимый developer workflow, самопроверку согласованной архитектуры и достоверные показатели качества в публичном описании репозитория.

## ADDED Requirements

### Requirement: Four public developer commands

Репозиторий SHALL предоставлять только Make-команды build, install, test и lint. Lint SHALL быть единым входом для проверок конфигурации, Go-кода и архитектуры; отдельные lint-config, coverage и clean targets SHALL NOT предоставляться.

#### Scenario: Public command surface
- **WHEN** разработчик перечисляет публичные Make targets
- **THEN** доступны ровно build/install/test/lint

#### Scenario: Unified lint
- **WHEN** разработчик запускает make lint
- **THEN** выполняются проверки согласованной конфигурации, Go-кода и архитектуры, а ошибка любой проверки завершает команду ненулевым кодом

### Requirement: Tests produce complete statement coverage

Make test SHALL выполнять тесты с production statement coverage, включая CLI subprocesses, и race-проверку. Итоговый процент SHALL вычисляться из объединённых counters с единственным учётом каждого production block. Отчёт SHALL содержать текстовый профиль, HTML и machine-readable summary.

#### Scenario: Combined coverage
- **WHEN** unit/integration tests и дочерние CLI-процессы завершаются
- **THEN** их counters объединяются без двойного знаменателя, а CLI main имеет реально покрытые statements

#### Scenario: Missing counters or failed race
- **WHEN** нет необходимых counters, тесты падают или race-проверка не проходит
- **THEN** make test завершается ошибкой, а успешное покрытие не имитируется

### Requirement: Read-only quality gate

Make lint SHALL NOT форматировать YAML, перегенерировать Markdown или исправлять исходники. Проверки SHALL использовать текущий конфиг и закреплённый инструмент; дублирующие вручную поддерживаемые manifests enabled/disabled SHALL NOT быть источником политики.

#### Scenario: Lint leaves inputs unchanged
- **WHEN** make lint выполняется на рабочем дереве
- **THEN** его файлы конфигурации, исходники и generated docs остаются побайтово неизменными

### Requirement: Three-layer AST self-check

Собственный конфиг SHALL назначать AST-слои только CLI, controller и services. Разрешены CLI → controller и controller → services. Обратные связи, CLI → services и межпакетные связи services без self-dependency SHALL запрещаться. Same-package вызовы SHALL оставаться разрешёнными.

#### Scenario: Permitted chain
- **WHEN** self-check анализирует CLI → controller → services
- **THEN** эти непосредственные зависимости разрешены

#### Scenario: Forbidden direct or resolved dynamic edge
- **WHEN** разрешённые source imports не препятствуют вызову CLI → services или services → controller
- **THEN** AST сообщает ast-dependency-denied для известной запрещённой цели, в том числе через разрешённый интерфейс

### Requirement: Unassigned packages use source import policy

Config, models и helpers SHALL NOT назначаться отдельным self AST-слоям. Их imports SHALL проверяться независимо. Загрузка этих пакетов как типового/value-flow контекста SHALL NOT означать применение к ним ast.depends.

#### Scenario: Foundation package
- **WHEN** models/config/helpers участвуют в проверке проекта
- **THEN** ограничения их исходных импортов действуют, но искусственные AST-слои для них не создаются

### Requirement: AST acceptance distinguishes errors and warnings

Архитектурный CI SHALL проходить при нуле ошибок. Неразрешённые динамические цели SHALL оставаться видимыми warnings и SHALL NOT скрываться ради pass. Operational/type-loading failures SHALL оставаться ошибками; нулевое число warnings SHALL NOT требоваться.

#### Scenario: Warnings without violations
- **WHEN** AST-прогон имеет unresolved warnings, но не имеет ошибок
- **THEN** CI сохраняет полный вывод и не объявляет анализ полным, а команда может завершиться успешно

### Requirement: Five truthful README badges

Краткий README SHALL содержать ровно пять бейджей: coverage, golangci CI, ARCH CI, последняя опубликованная GitHub Release и schema draft-01. Coverage SHALL происходить из реального объединённого отчёта, CI статусы — из соответствующих workflows; значения SHALL NOT подставляться как фиктивный pass.

#### Scenario: Badge provenance
- **WHEN** README отображает бейджи
- **THEN** каждый имеет реальный источник и ссылку на отчёт, workflow, release или актуальное описание схемы

#### Scenario: First unpublished CI setup
- **WHEN** workflows ещё не запускались на GitHub
- **THEN** локальная приёмка не утверждает удалённый CI pass или публикацию coverage

### Requirement: Trusted coverage publication

Публикация coverage-бейджа SHALL использовать результат успешного доверенного main-run и фиксировать source commit. Pull requests SHALL NOT получать write credentials для публикации. До успешного измерения SHALL NOT публиковаться выдуманный процент.

#### Scenario: Fork pull request
- **WHEN** тесты запускаются из fork PR
- **THEN** отчёты доступны как CI artifacts без записи в badge-ветку или использования publish credentials

### Requirement: Current-tree cleanup preserves history and tests

Актуальные code/docs/specs SHALL описывать текущую схему и структуру без устаревших рабочих путей. Исторические changes/acceptance и Git-история SHALL сохраняться. Удаление fixture-файлов SHALL NOT удалять assertions точного CLI-вывода или проверки отклонения невалидного конфига.

#### Scenario: Inline golden expectations
- **WHEN** маленькие CLI goldens переносятся из testdata в test cases
- **THEN** сравнение полных expected bytes и детерминированности продолжает выполняться без папки testdata

#### Scenario: Historical audit
- **WHEN** актуальные пути и main specs обновлены
- **THEN** завершённые change-артефакты и исторические отчёты не переписаны
