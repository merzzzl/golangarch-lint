# Design

## Context

Мотивация и полный scope — proposal.md; новые контракты — specs/.
Все предыдущие changes завершены, но их дельты ещё не перенесены в main specs.
Рабочий проект поддерживает draft-01; main specs пока описывают снятые формы.

Фактически обнаружено:

- Controller имеет только Lint/Docs; Format находится в config.Load FormatOnly.
- Helpers содержит CLI command builder, prefix policy и filesystem validation.
- CLI testdata содержит только clean.txt (1 строка) и warning.txt (2 строки).
- Makefile имеет лишние lint-config/coverage/clean; lint изменяет YAML/Markdown.
- coverage.sh корректно объединяет unit/integration и instrumented CLI counters.
- CI workflows отсутствуют. Последний опубликованный GitHub Release, проверенный
  read-only API во время планирования, — v1.2.1; это версия release, не схемы.
- Проба трёх согласованных AST-слоёв на временной копии конфига дала
  0 ошибок / 35 unresolved warnings, exit 0. Отчёт:
  `/tmp/opencode/self-ast-plan.7YiiRd/three-layer-report.txt`.
  Рабочий YAML этой пробой не изменялся.

## Goals / Non-Goals

**Goals**

- Локализовать domain logic, сделать действия controller независимыми.
- Упростить публичные команды без потери coverage, race или проверок.
- Привести актуальное дерево и справочники к текущему контракту.
- Проверять только согласованную AST-цепочку и честно показывать ограничения.
- Подготовить реальные CI/badges, не подменяя удалённый результат локальным.

**Non-Goals**

- Переписывание Git или завершённых changes/acceptance; archive.
- Новые CLI-флаги, схема после draft-01, поддержка снятых форматов.
- Изменение Go directive/dependencies, согласованных 82 линтеров или их policy.
- AST-слои для config/models/helpers, анализ test variants или обязательный
  нулевой warning count.
- Реальный commit/push/release и выдача непроверенного GitHub pass во время apply.

## Decisions

### D0. Implementation clarification: current policy is authoritative

The user explicitly confirmed adapting code to the current prohibitions.
Do not apply D2/D3's proposed new config/service imports or public APIs merely
because they appeared in the initial plan. Only explicit naming/path changes
and D7's three-layer AST are pre-approved.

Services must consume data-only models, not config types. Controller converts
validated config to those models, preserving nil/empty distinctions and copying
mutable data. Config must not import helpers; command construction belongs to
controller and configuration grammar validation stays local to config.

Selector filesystem checks belong to each selecting service at its inventory
boundary, not a new config API (which services are prohibited from importing).
Keep these checks equivalent, with regression cases for literal-file selectors.

The user subsequently approved exactly `Config.Format`, returning formatted
document bytes. YAML formatting remains in config, atomic output belongs to
controller. Do not introduce a formatter service or permit any new source imports.
The original D3 service proposal is replaced by the agreed boundary below.

Baseline sync may wait independently: history lacks the retirement marker
required by the sync skill. Do not edit historical metadata or silently delete
main capabilities to bypass that prerequisite.

The user separately approved the resolution: mark only this active change with
retire_capabilities, add removal deltas for configuration-migration/signatures,
and sync only those two current deltas before historical baseline sync.
Completed change metadata/content remains byte-identical.

### D1. Сначала актуальные main specs, без переписывания истории

Для main-spec baseline сначала применить только два согласованных retirement
delta текущего change. Затем синхронизировать завершённые дельты последовательно:

1. simplify-config-draft-01;
2. add-ast-layer-dependencies;
3. imports-explicit-permission-list;
4. format-config-and-action-flags;
5. align-code-with-linters;
6. modernize-golangci-config.

Последние два tooling changes не создают выдуманных runtime requirements.
Использовать sync, не archive; исходные changes, tasks и acceptance не редактировать.
Для simplify-config-draft-01 выбрать восемь оставшихся delta paths, не применяя
его retirement paths повторно: удаление уже выполнено текущим marked change.
Удалённые всеми требованиями capability-файлы configuration-migration/signatures
не оставлять в main как действующую документацию; учитывать их снятие в sync.
Остальные main specs должны описывать кумулятивный действующий контракт.

Это prerequisite для новых дельт: config-formatting и requirement Self-contained
validation reference уже введены предыдущим change, но пока отсутствуют в main.
Их имена не изобретены текущим proposal. Новые дельты применяются к результату
синхронизации, не к исторической конфигурации.

Очистка касается текущих исходников, docs, embedded/generated reference и main
specs. Из поиска исключаются `.git`, исторические changes/acceptance и временные
артефакты. Версии Go, инструментов и зависимостей не являются версиями схемы и
не удаляются. Generic negative tests продолжают отвергать неподдерживаемые
версии/неизвестные поля без каталога снятых форматов и migration-инструкций.

### D2. Переименования и узкая ответственность helpers

| Текущее | Целевое |
| --- | --- |
| internal/dto | internal/models |
| dto.Scope[L,F] / scope.go | models.SourceSet[L,F] / source_set.go |
| internal/services/scope | internal/services/selection |
| docs/scope.md | docs/for.md |

Обновить реальные imports, identifiers, fixtures, parser test seams, source
политику и generated docs; не добавлять compatibility aliases.
Термин declarations как операция над Go-декларациями остаётся действующим,
но документация не изображает его удалённым YAML-блоком.

| Операция из helpers | Владелец |
| --- | --- |
| DocsCommand и сборка invocation для Markdown | private helper controller/docs.go |
| ExpandPrefix | private helper services/declarations |
| ReceiverName | private helper services/declarations |
| IsStdlibPackage | private helper services/imports |
| ValidatePackagePaths | inventory boundaries selection/astcheck, без нового config API |
| GlobMatch/GlobMatchSegments/GlobSplitPath/ValidateGlob | helpers |

У helpers нет config/CLI/filesystem знаний, domain addresses и внутренних
зависимостей. Config.Validate остаётся чистым. Независимые selection/astcheck
проверяют literal filesystem selectors на своих inventory boundaries; короткие
проверки сохраняют одинаковый контракт без межсервисного импорта или config API.
Models — data-only; ошибки, IO и domain policies не переносятся туда.

### D3. Три независимые команды и чистый Config.Format

Controller.New больше не требует заранее загруженный cfg: formatter-only
invocation не должен зависеть от go.mod. Controller получает config явно в
Lint/Docs, сохраняет parser seam для parse-once tests и не использует nil-config
или фиктивный пустой config как скрытый режим.

Для данных вызова использовать простой models.Invocation с Root/ConfigPath.
Целевая форма внутренних entry points:

- Format(cfg, document metadata) → resolved YAML path/error;
- Docs(cfg, invocation) → Markdown/error;
- Lint(root, cfg, report) → error.

Каждый entry point размещается в своём lint.go/docs.go/format.go. CLI загружает
module-aware cfg только для Docs/Lint, при совместном запуске переиспользует его.
Format выполняется раньше этой загрузки. Установка output permissions/exit
messages и порядок actions сохраняются; одного действия недостаточно для
неявного запуска другого.

Config.Load только читает и строго декодирует документ: по умолчанию module-aware,
с typed LoadOptions.Raw — без go.mod. Не выполняет форматирование или запись.
LoadMetadata несёт выбранный Path и исходные Data вне semantic YAML model.
Main явно вызывает Load, затем cfg.Validate() error, затем выбранные действия.
Validate не принимает bytes, не декодирует документ и проверяет только уже
загруженное состояние без IO. Load не выполняет semantic Validate неявно.
Чистый Config.Format(data []byte) возвращает канонические []byte/error, сохраняя
YAML graph и проверяя semantic round trip. Не создаёт файлов.

Controller.Format получает готовые raw cfg/document от main, вызывает
Config.Format и свой atomic output; скрытого Load в controller нет.
При сочетании действий main после format заново загружает module-aware cfg и
явно вызывает Validate перед Docs/Lint.
Config.Validate остаётся без IO. FormatOnly удаляется, а не переименовывает
скрытое действие: новый Raw регулирует только загрузку и не пишет на диск.
Новый сервис и import permissions не нужны. Единственное отдельно согласованное
добавление declaration permission — Config.Format рядом с Load/Config.Validate
в config/package.go.

### D4. Удаление баннера без удаления комментариев

Убрать prepend managed header, зависимость formatBytes от команды Docs и
ненужный command building в форматировании. Полный собственный начальный блок
можно распознать для удаления; чужие/неполные блоки не удалять произвольно.
Пользовательские комментарии после блока сохраняются.

Регрессии: header отсутствует после первого/повторного format, aliases/merge,
missing/null/[], quoting/order/permissions/atomic errors/symlinks не меняются.
Проверять отдельный Format без go.mod и без создания Markdown. DO NOT EDIT
сгенерированного GOLANGARCH.md сохраняется: пользователь отменил YAML-баннер,
а не происхождение generated Markdown.

### D5. Небольшие тестовые данные вместо отдельной папки

clean.txt и warning.txt — реальные эталоны CLI output, а не build artifacts.
Внести expected bytes в test cases TestReports, включая newline, адрес правила
и итоговые counters. Удалить обе файла и пустую testdata только после переноса
всех чтений; не заменять exact comparison проверкой одной подстроки.

### D6. Два скрипта и четыре Make targets

Удалить scripts/linters.enabled.txt, linters.disabled.txt, lint-config.sh и
coverage.sh после переноса нужного поведения. Не создавать manifests с другими
названиями или новый обширный embedded smoke framework вместо старого.

- scripts/test.sh: instrumented normal tests + CLI children, native covdata
  merge, unique-block/CLI-main guards, text/HTML/JSON coverage, затем race.
  Единый TEST_OUTPUT_DIR (по умолчанию fresh temp outside sources) даёт CI
  стабильные пути к итоговым файлам. Нет отдельного неинструментированного
  normal run перед теми же instrumented tests.
- scripts/lint.sh: internal modes all/golangci/arch для повторного использования
  в CI; публичный make lint запускает all. Config verify + vet + pinned
  golangci + собственный --lint. Не запускать --fix/--format/--docs.
- Makefile: только build/install/test/lint. Build/install сохраняют обычную Go
  сборку/установку; lint использует build и один script entry point, test —
  один test.sh. Отдельных coverage, clean и lint-config нет.

Политика берётся из `.golangci.yml`/version pin. Enabled-set можно сохранить в CI
artifact для review upgrade, но не как второй tracked source of truth.
Регрессионные проверки форматирования/CLI/контрактов находятся в обычных Go
tests; schema verify остаётся частью lint. Существующие clean/negative analyzer
probes, отбрасывание loader failures и проверки formatter idempotence/rewrite
сохраняются в компактной проверке lint.sh без tracked manifests. Для formatter
использовать ожидаемый результат текущих настроек вместо снятого extra-rules:
историческая equivalence уже доказана в предыдущем acceptance.

### D7. Точная область self AST

```yaml
ast:
  - name: cli
    for: ['cmd/golangarch-lint']
    depends: [controller]
  - name: controller
    for: ['internal/controller']
    depends: [services]
  - name: services
    for: ['internal/services/*']
    depends: []
```

Services включает selection/astcheck и остальные реальные сервисы.
Отсутствие services в собственном depends сохраняет запрет межсервисных
пакетных зависимостей; same-package вызовы не запрещаются.

Config/models/helpers не назначены AST-слоям. Их imports проверяются source
политикой, как и внешние/stdlib imports. Они могут загружаться для type/value-flow
контекста: это не обещание, что AST никогда их не читает или что их load errors
игнорируются. AST не становится транзитивным глобальным запретом для всего
репозитория.

Самопроверка должна давать 0 ошибок. Warnings сохраняются в логах, не скрываются
и не превращаются искусственно в ошибки. Текущие 35 warnings — baseline
планирования, не фиксированная квота и не обещание полного разрешения callbacks.
Нет массовых hints ради обнуления счётчика; known forbidden targets остаются
ошибками даже при unresolved части.

Проверить positive chain и negative CLI→services/services→controller на
type-correct fixtures. Для доказательства работы AST нужны разрешённые source
imports или DI через models interface, а не только обычный import-denied.
Adapt self-mutation fixtures к разделённым source/typed контрактам; реальный
project gate всегда использует включённый self AST.

### D8. Docs текущей схемы и краткий README

Целевой набор docs: README.md, usage.md, configuration.md, for.md, layout.md,
imports.md, ast.md, architecture.md. Declarations-информацию объединить с
layout.md (types/vars/consts/funcs); удалить declarations.md и release-draft-01.md,
обновив все ссылки и тесты. Root overview описывает version/layouts/rules/ast.

README остаётся примерно текущего размера (ориентир до 50 строк), с коротким
описанием, quick start, одним актуальным примером и ссылкой на docs index.
Исторический OpenSpec proposal не является пользовательской инструкцией.

Ровно пять badges:

1. coverage — Shields endpoint JSON из реального merged profile;
2. golangci CI — GitHub Actions lint.yml status;
3. ARCH CI — GitHub Actions arch.yml status;
4. release — GitHub latest published release, не config version и не
   самопровозглашённая версия текущего незарелизенного дерева;
5. config — draft-01 с проверкой согласованности с текущей схемой.

Каждый badge ведёт к своему отчёту/workflow/release/schema. Не добавлять шестой
badge для tests или license. Не фиксировать вручную текущие 90.89% или v1.2.1.

### D9. Реальные CI и безопасная публикация coverage

Официальные actions фиксируются проверенными refs. Workflows используют общий
script code, не другую независимую реализацию lint/test.

- test.yml: make test, artifacts профиля/HTML/summary; compatibility Go 1.25,
  основной run Go 1.26.
- lint.yml: script golangci mode (config verify/vet/full pinned linter), Go 1.26.
- arch.yml: make build и script arch mode, настоящий root self AST и полный log.

Pull requests выполняются с read permissions и без publish secrets. Доверенный
успешный push main может публиковать только coverage JSON/SVG на отдельную
badge-ветку встроенным GITHUB_TOKEN в изолированном publish job с минимальным
contents:write. Endpoint фиксирует source SHA и измеренный процент; обновление
badge-ветки не запускает recursive main workflows. Внешний Codecov/token не нужен.

Во время apply не делать git push и не создавать release. Локально проверить
workflow syntax, script modes и badge data generation; удалённые statuses и
публикация подтверждаются только после будущего реального GitHub run.
Отсутствие repo permission — явный deployment prerequisite, не фиктивный pass.

## Risks / Trade-offs

- [Переименование ломает self-policy/test seams] → единый rename map, source/
  typed mutation tests и review точных permissions, без глобального allow.
- [Format требует cfg/module из-за constructor] → New без cfg, чистый
  Config.Format и raw Load без записи; module-free regression.
- [Удалён полезный coverage сборщик] → перенос native merge/CLI guards в test.sh,
  сверка denominator/provenance до удаления старого скрипта.
- [AST зелёный, потому что всё исключено] → ровно 3 слоя с реальными matches,
  forbidden dynamic-edge regression и открытый warning log.
- [README обещает несуществующий remote pass] → разделить local verification и
  first GitHub deployment; реальные badge sources.
- [Поиск старых версий удаляет историю/версии инструментов] → явные границы D1
  и проверка неизменности completed changes.

## Migration Plan

Sync approved main-spec baseline; переименовать модели/selection и переместить
domain helpers; разделить controller/formatter; удалить banner/testdata с
регрессиями; включить согласованный self AST; заменить scripts/Make; обновить
docs/CI/badges; выполнить четыре Make-команды и strict validation.
Откат касается только собственных правок этого change. Не удалять предшествующую
незакоммиченную работу и не переписывать историю.
