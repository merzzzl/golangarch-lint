# Design

## Context

Мотивация и границы — в proposal.md. Изучены текущие конфиги, config/controller/
service entry points, CLI subprocess harness, self-mutation тест и отчёты обоих
линтеров. Рефакторинг опирается на реализованные четыре предыдущих changes,
а не на ещё не синхронизированные main specs.

Последние измерения: golangarch — 55 errors/0 warnings; golangci-lint v2.16.0 —
862 findings. Из них 504 wsl_v5, 68 nlreturn, 63 paralleltest, 58
exhaustruct_v5, 43 revive; есть также ошибки обработки ресурсов, wrapcheck,
err113, noctx, gosec и организации тестов.

Исходные SHA-256 неизменяемых правил:

- `.golangarch.yml`: `7399a6f1d42d94486001f24ad230c6bf3ef763fa4b6123ac66e469a0918e4583`
- `.golangci.yml`: `7da1252992f25065dde33ed23ead628e9723d36f6330567680035f903a59e1ac`

Это hashes после явно запрошенного пользователем форматирования, а не до него.
Во время apply пользователь отдельно подтвердил новую исходную точку для
`.golangci.yml`: внешняя правка удалила одну пустую строку перед issues, без
изменения правил. Предыдущий hash — 50ae6f66c2af20c85a0c60341f3f72020cf0870de2e505ae73e92ee63493fbca.
Если файлы изменит сам пользователь в ходе работы, не восстанавливать их
автоматически: остановиться и согласовать новую исходную точку.

## Goals / Non-Goals

**Goals**

- Получить ноль findings обоих линтеров на всём репозитории с исходными правилами.
- Сохранить draft-01, текстовый CLI/action order/exit codes, selection/fallback,
  permissions, formatter presentation graph и typed-analysis semantics.
- Не терять assertions при реорганизации тестов; полный test/race suite
  проходит без исключения `TestSelfMutations/path`.
- Дать statement-weighted coverage production-пакетов, включая код CLI,
  проверяемый subprocess-тестами, с воспроизводимыми командами.

**Non-Goals**

- Стабильность имён API под `internal/` при неизменном внешнем поведении.
- Подгонка результата отключением checks, новыми nolint/nosec/ignore,
  build tags, сокращением набора пакетов или downgrade инструмента.
- Произвольный target покрытия (например 100%): пользователь запросил
  измеренный процент, а не новый порог.
- Новые возможности, глобальная переработка алгоритмов, новые runtime-зависимости,
  sync/archive/commit/push или откат существующих незакоммиченных изменений.

## Decisions

### D1. Правила фиксируются, а не подстраиваются под реализацию

Хеши обоих YAML сравниваются до и после всех quality checks. Нельзя менять
scope/layout/imports/depends, линтерный конфиг или runner-флаги для подавления
findings. Не добавлять suppression в код. Существующие suppression не расширять;
где есть finding, исправлять сам код.

Версия golangci-lint фиксируется на v2.16.0 — той, которая реально запустилась
через Go 1.26 и дала текущую диагностику. `default: all` включает новые проверки,
в том числе exhaustruct_v5; факт старого disable exhaustruct не используется для
удаления новой проверки. Чистым считается полный запуск, без `--new`/diff-filter.

Альтернатива изменить конфиги/взять более старый инструмент отклонена по
требованию пользователя.

### D2. Реальное размещение под filename-bound архитектуру

- Config: все exported модели и их UnmarshalYAML — в types.go; допустимые
  sentinel errors/приватные константы — в package.go. VersionCurrent становится
  внутренней константой, без изменения строки draft-01.
- Controller: тип и New — в package.go, Lint и Docs — в lint.go и docs.go.
- Services: Service, New и публичный Run — в package.go. Run делегирует
  private `run...`-реализации в run.go; вспомогательные методы переименовываются
  либо перемещаются под настоящий префикс своего файла.
- AST вспомогательные модели становятся private и живут в разрешённой
  package.go области. Сигнатуры, constructors и tests обновляются совместно.
- Helpers/DTO сохраняют существующие filename-bound exported имена;
  новые helpers при необходимости получают отдельный соответствующий файл.
- В cmd остаётся разрешённый top-level main; локальные closures и локальные
  named constants позволяют устранить magic numbers без новых запрещённых
  package declarations.

Публичный Service.Run в run.go **не** соответствует текущему common fallback:
он разрешён только обычной package.go leaf. Это исправляется физическим
размещением, не новым исключением.

Альтернатива разрешить любые private/public методы в common отклонена.

### D3. Config entry points без запрещённых Parse/Format

Внешний CLI не меняется. Единственный допустимый exported free function
config.Load остаётся основной точкой входа; добавить optional typed load options
в types.go, с явно именованным format-only режимом. Default вызов Load с двумя
аргументами сохраняет module-aware поведение; format-only делает raw discovery,
валидацию и атомарную запись без go.mod/source/type loading.

Модель options не входит в YAML Config. Режим не выражается magic-строкой и
не определяется неявно по отсутствию go.mod. Resolved path для сообщения CLI
возвращается через отдельную nonsemantic metadata, не YAML-поле и не новые
permissions.

Config.Validate находится в package.go; через typed/optional input она обслуживает
строгую raw-валидацию, сохраняя проверку уже собранного Config без IO. Decode,
imports provenance и schema validation делегируются private filename-bound
helpers. Текущие Parse/Format call sites и тесты переходят на эти допустимые
входы. Сохранить ошибки unknown fields/multiple documents/cycles, root substitution,
nil/empty/presence и raw-format round-trip.

Альтернатива перенести YAML formatter в CLI/новый service отклонена:
их текущие imports не разрешают yaml.v3. Скрытый возврат module-aware Config
из format-only режима также недопустим.

### D4. Устранение golangci findings без изменения смысла

Сначала архитектурные переименования/перемещения и compile/tests, затем
форматирование и типовые исправления, затем ручные correctness-проверки:

- err113: статические sentinel errors в разрешённых package.go и `%w` с
  контекстом, сохраняя полезные адреса правил/ошибки для пользователя.
- errcheck/wrapcheck: явная обработка Close/Remove/IO и контекста ошибок.
  Cleanup удаляет только собственные временные файлы; нельзя скрывать запись,
  потерю permission bits или concurrent-edit failure.
- noctx: CommandContext с test context/ограниченным временем для subprocesses;
  TestMain использует свой bounded context.
- gosec: устранение небезопасного path handling с проверенной локальной областью
  файловых операций, а не добавление #nosec. Сохранить cwd/root resolution и
  явный отказ formatter для symlink-конфига.
- exhaustruct_v5: явная корректная инициализация owned/external структур.
  Нельзя механически заменить существующие defaults значениями другого смысла.
- mnd/style/revive/staticcheck: named constants, идиоматические control flow,
  whitespace/ordering/formatters без изменения policies или алгоритмов.
- Unicode fixtures сохраняют проверяемые значения; допустимо эквивалентное
  написание escape-последовательностями вместо удаления Unicode coverage.

Автоисправления можно применять только в выбранных source/test файлах.
После каждого пакета — compile и его регрессии; общий uncommitted diff содержит
предыдущую работу и не является областью, которую можно сбросить целиком.

### D5. Тесты должны проходить, а не исчезать

Преимущественно external `_test` packages и поведенческие проверки через
допустимые entry points. Для действительно необходимых whitebox assertions
разрешён стандартный минимальный test-only export bridge (`export_test.go`),
если он проходит текущий testpackage, а не изменение его настроек или перенос
всего suite в имя файла, обходящее проверку.

Изолированные тесты/подтесты параллелятся. Общие mutable state, chdir и
process-wide env не добавляются ради paralleltest; предпочтительны cmd.Dir,
cmd.Env и отдельные temporary projects. Сохранить инструментированные проверки
parse-once, loader opt-in, concrete-target refinement, AST hint trust/grammar,
provenance, invalid configs и atomic formatter failure paths.

SelfMutations/path сейчас неверен: пустой extra.go разрешён common fallback.
Заменить его положительным case разрешённого extra.go и отрицательным case
объявления, нарушающего действующий filename/declaration pattern. Отдельная
layout-unmatched регрессия остаётся на явно закрытом layout fixture, где путь
действительно запрещён. Нельзя заставить runtime запрещать extra.go, добавлять
t.Skip, ослаблять assertions или скрывать тест через -skip.

### D6. Воспроизводимые quality commands

Makefile/документация используют закреплённый `go run ...@v2.16.0`, а не требуют
заранее установленного бинарника. Инструменты в текущем окружении запускаются
с доступным Go 1.26 в PATH; module directive остаётся Go 1.25.

Финальные gates:

1. `go test -count=1 ./...`
2. `go test -race -count=1 ./...`
3. `go vet ./...` и сборка CLI.
4. `go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./...`
5. Собранный `golangarch-lint --format --docs --lint .`: exit 0,
   `0 error(s), 0 warning(s)`, deterministic docs и неизменные hashes правил.
6. Strict OpenSpec validation и diff review без правок правил/новых suppression.

Никакой из текущих baseline failures не принимается как финальное исключение.
Только после этих gates закрывается прежняя задача 10.2 с ссылкой на acceptance.

### D7. Coverage — фактические statements всего production-кода

Сначала зелёные тесты, затем отдельный atomic coverage run со всеми production
пакетами (`-coverpkg=./...`), без зависимости от test cache. Не усреднять проценты
пакетов арифметически: итог — покрытые statements / все statements.

Сейчас CLI TestMain вызывает обычный `go build`; тесты через subprocess поэтому
не учитываются в стандартном coverprofile. Для coverage-run harness собирает
бинарник с `-cover -covermode=atomic` и одинаковым module-wide coverpkg.
Каждый child получает отдельный GOCOVERDIR через cmd.Env (не global t.Setenv).
Включить также запускаемую из generated shell guidance CLI-команду.

Собрать unit/integration covdata и CLI covdata штатными Go coverage tools в
один профиль с объединением по исходным production blocks. Сохранить
воспроизводимые команды merge/textfmt/`go tool cover -func`, один и тот же
coverage mode и знаменатель. Не складывать проценты отдельных запусков и
не удваивать statements пакетов, встречающихся в нескольких бинарниках.

Итоговый отчёт содержит:

- production package set, Go/tool versions и команды;
- weighted total и per-package statement coverage;
- CLI subprocess coverage и подтверждение, что код main действительно учтён;
- профиль и при необходимости HTML в отдельном каталоге артефактов;
- основные непокрытые ветки/ограничения. Не называть statement coverage
  branch coverage и не выдавать незавершившийся suite за финальный результат.

Порог не вводится. Нельзя исключать трудные функции/пакеты ради красивого числа.
Сборка instrumented CLI — только test/tooling, обычный релизный binary
не становится покрываемым и не печатает coverage предупреждения.

## Risks / Trade-offs

- [Массовый перенос ломает имена/контексты] → сначала связанная архитектурная
  стадия с call-site updates, затем независимые исправления по пакетам.
- [Public internal API не помещается в правила] → допустимые typed entry points
  D3; не сохранять запрещённый wrapper ради старого внутреннего имени.
- [Автоfix меняет поведение или чужую работу] → узкая область edits, регрессии,
  никаких reset/широких cleanup.
- [Parallel tests конфликтуют с env/fixtures] → subprocess-local environment,
  отдельные directories, race gate после реорганизации.
- [Coverage subprocess незаметно нулевое] → инструментированный CLI и проверка
  появления его counters, общий native coverage merge.
- [Новые линтеры в default: all] → фиксировать v2.16.0, не менять rules.

## Migration Plan

Зафиксировать текущие hashes/reports; выполнить D2–D3, затем D4–D5 по пакетам,
подключить quality/coverage tooling, выполнить D6–D7 и оформить acceptance.
Сохранить прежние changes и пользовательские незакоммиченные правки.
Откат при необходимости ограничивается собственными правками этого change,
без автоматического восстановления/удаления чужих файлов.

Рефакторинг не требует delta specs (`skip_specs: true`). При отдельной будущей
синхронизации порядок: simplify-config-draft-01 → add-ast-layer-dependencies →
imports-explicit-permission-list → format-config-and-action-flags →
align-code-with-linters. Здесь sync/archive не выполняются.
