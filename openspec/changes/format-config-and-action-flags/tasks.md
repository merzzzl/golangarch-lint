# Tasks

Предпосылка: применён imports-explicit-permission-list. Контракты — в specs,
детали — в design. JSON удаляется полностью; вариант с --json отменён
позднейшим уточнением пользователя. Formatter не удаляет и не добавляет ключи:
missing/null/[] сохраняются, включая пустой imports.

## 1. Formatter YAML

- [x] 1.1 Разделить discovery/raw read и module-aware config.Load, добавить formatter entry point в config без source/type loading; проверить discovery priority, cwd-relative --config и format без go.mod тестами.
- [x] 1.2 Реализовать yaml.Node styles: indent 2, single-quoted значения, flow scalar lists, block imports/structural lists; добавить golden/round-trip tests для апострофов, $, glob, Unicode и multiline scalars и описать стиль в docs/configuration.md.
- [x] 1.3 Сохранить все ключи, различия missing/null/[], anchors/aliases пустых списков и явные empty overrides YAML merge; проверить неизменность semantic Config, node kinds, comments, порядка и унаследованных разрешений после format.
- [x] 1.4 Добавить идемпотентный AI boilerplate в YAML с GOLANGARCH.md и --docs-командой для того же конфига; проверить повторный format, custom path с пробелами/апострофом, anchors/placeholders и сохранение пользовательских комментариев.
- [x] 1.5 Валидировать результат перед atomic replace, сохранять permission bits, отклонять symlink-файл; проверить failure/no-change fixtures, cleanup только собственного temp file и неизменность GOLANGARCH.md при отдельном format.

## 2. CLI action flags и только текст

- [x] 2.1 Заменить subcommands на --format/--docs/--lint/--config/--help, требовать двойной дефис; проверить table-driven CLI cases для help без actions и с --help, unknown/single-dash flags, значений путей, лишних roots и отсутствия config IO при help; обновить usage/help текст.
- [x] 2.2 Выполнить action pipeline format → docs → lint с независимым выбором и fail-fast operational errors; проверить все комбинации, перестановки/повторы флагов, семантически тот же config после format и сохранение успешной записи format при ошибке docs.
- [x] 2.3 Удалить JSON encoder и форматные flags/goldens, перевести CLI tests на text assertions; проверить rejection --json/старых format flags, severity/counters, order/provenance, warning-only успех, AST violations и operational exit codes.
- [x] 2.4 Обновить README/docs/usage, Makefile и исполняемые examples на двойные action flags, убрать JSON examples; проверить smoke-команды из docs и отсутствие активных вызовов старых подкоманд вне исторических OpenSpec artifacts.

## 3. Самодостаточный GOLANGARCH.md

- [x] 3.1 Добавить DO NOT EDIT и актуальную --docs-команду с отдельной invocation/path metadata; проверить default/custom config goldens, shell quoting, отсутствие дублей и generation без source/type loading.
- [x] 3.2 Заменить index headings естественными Package/Packages matching/For files matching/For directories matching/For other files/packages/Layer; проверить exact/glob/multiple roots, nested layouts и fallback fixtures без rules[i]/layout[i]/ast[i] в MD.
- [x] 3.3 Написать вводный reference по checklist D7 design: форматирование, schema/defaults, selectors/exclude, glob/fallback/overlap, декларации/receiver/prefixes, YAML merge, imports/std, AST/hints и ошибки; проверить полноту checklist тестами и примерами без обращения генератора к git/source.
- [x] 3.4 Экранировать $ в ordinary Markdown prose, сохранив literal placeholders в inline/fenced code; проверить golden cases для root/public/private placeholders, идемпотентность и копируемость YAML/Go/shell examples.
- [x] 3.5 Обновить описания генерации в docs и перегенерировать GOLANGARCH.md новым --docs без автоматической перезаписи self-config; проверить golden/determinism и соответствие документа новым imports/defaults/CLI требованиям.

## 4. Сквозная приёмка

- [x] 4.1 Прогнать go test -count=1 ./..., go test -race -count=1 ./..., go vet ./... и build; записать результаты/исходные self-layout blockers отдельно в acceptance.md, не ослабляя пользовательские правила.
- [x] 4.2 Проверить собранным бинарником --format --docs --lint на временных fixtures, help/errors и отсутствие JSON, затем openspec validate format-config-and-action-flags --strict и diff; записать идемпотентность, policy equivalence, generated docs и порядок последующей синхронизации.

## Workflow follow-up

- Сначала реализовать imports-explicit-permission-list; затем этот change.
- Синхронизация/архивация follows порядок simplify-config-draft-01,
  add-ast-layer-dependencies, imports-explicit-permission-list,
  format-config-and-action-flags, только после отдельного запроса.
- Commit, push, release и рефакторинг исходников под новые self-rules не входят
  в эту задачу без отдельного запроса.
