# Proposal

## Why

Настройки golangci-lint содержали deprecated-настройки и не отражали осознанно
выбранную политику проверок. Пользователь согласовал новый набор, диагностические
прогоны и выполнение задачи до нулевого lint без изменения поведения приложения.

## What Changes

- Оставить схему `"2"` и закреплённый golangci-lint v2.16.0.
- Использовать `default: all` и 33 явных отключения: 82 активных линтера.
  Проверять состав по именам, а не только количество; deprecated не активны.
- Включить все внутренние проверки revive/gocritic/staticcheck/govet.
  У revive отключены только line-length-limit, add-constant,
  cognitive-complexity, cyclomatic, function-length, max-public-structs.
- У gosec установить low/low; по отдельным явным решениям пользователя
  отключить G204/G304/G306. Они конфликтуют с намеренными CLI-операциями и
  тестами прав файлов. Не добавлять адресных подавлений вместо этих решений.
- Перенести gofumpt.extra-rules в group-params/clothe-returns/balance-calls,
  сохранив четыре форматтера и gofmt rewrite-rules.
- Исправить оставшиеся диагностики исходников/тестов, не меняя CLI, YAML,
  архитектурных ограничений и проверки сохранения/нормализации прав файлов.
- Добавить исполняемые config/inventory/negative/formatter smoke tests,
  Makefile target и developer docs; выполнить полные quality gates.

## Capabilities

### New Capabilities

Нет: developer tooling и рефакторинг без новых пользовательских возможностей.

### Modified Capabilities

Нет. `skip_specs: true`; runtime-контракты draft-01, CLI и архитектурного
валидатора не меняются. Исторические main specs не синхронизируются этим change.

## Impact

- `.golangci.yml`, Makefile, scripts, docs, Go source/tests и acceptance reports.
- `.golangarch.yml`, Go directive и runtime dependencies не меняются.
- Toolchain для golangci-lint — Go 1.26; target приложения остаётся Go 1.25.
- Source cleanup раньше выполнялся при неизменных правилах; новые конфигурационные
  решения авторизованы отдельно и не переписывают историческую приёмку.
- Commit, push, release, spec sync и archive не входят в задачу.
