# Tasks

Контракт рефакторинга — proposal.md и design.md; delta specs намеренно отсутствуют
(`skip_specs: true`). Правила обоих линтеров неизменны. Все задачи проверяются
на совокупном рабочем дереве без отката прежних незакоммиченных изменений.

## 1. Фиксация исходной точки

- [x] 1.1 Сверить hashes обоих конфигов с design D1, сохранить актуальные полные выводы golangarch/golangci v2.16.0 и test suite в acceptance/artifacts; проверить, что baseline findings и известный SelfMutations/path не выданы за pass и новые исключения не добавлены.

## 2. Архитектурное размещение и внутренние API

- [x] 2.1 Перенести exported config-модели/UnmarshalYAML в types.go, допустимые errors/constants и Config.Validate в package.go, приватную validation/decode логику под filename prefixes; обновить тесты и проверить config schema/version/aliases/glob/provenance cases без изменения YAML.
- [x] 2.2 Заменить запрещённые config.Parse/config.Format допустимыми typed entry points D3 и обновить все call sites; проверить formatter/config/CLI cases для format без go.mod, module-aware default Load, missing/null/[], aliases/merge, atomic failure, symlink, custom commands и равенства permissions; обновить docs/architecture.md.
- [x] 2.3 Разнести Controller/New/Lint/Docs по разрешённым файлам; обновить соответствующие tests и исправить SelfMutations/path через положительный fallback case, настоящий forbidden-declaration case и отдельный закрытый layout fixture; проверить controller suite, parse-once, independent pipelines и отсутствие skip.
- [x] 2.4 Разместить публичные Service.Run в package.go всех сервисов с private filename-bound реализациями; обновить имена/helpers/call sites и tests, проверить scope/layout/declarations/imports/templater регрессии, deterministic generated docs и отсутствие новых межсервисных imports.
- [x] 2.5 Привести astcheck Service/модели/методы к неизменному service layout, сделать внутренние модели private и обновить fixtures/test seams; проверить полный astcheck suite, loader opt-in, VTA targets, same-package/self-layer permissions, unknown warnings и trusted hints; актуализировать внутреннее описание docs/architecture.md.

## 3. Полное устранение golangci findings по пакетам

- [x] 3.1 Исправить config errors/wrapping/resources/initializers/formatting и связанные тесты по D4–D5 без suppression; проверить config suite и отсутствие config findings в полном golangci отчёте, сохранив Unicode/merge/comments/atomicity coverage.
- [x] 3.2 Исправить controller/helpers/DTO и их тесты: wrapping, explicit initialization, testpackage/test isolation и style; проверить соответствующие suites, provenance, all documented YAML examples и отсутствие findings этих пакетов.
- [x] 3.3 Исправить scope/layout/declarations/imports и их тесты под все включённые checks, включая external tests/parallelism; проверить selection/fallback/overlap, closed imports/defaults и отсутствие findings этих сервисов.
- [x] 3.4 Исправить astcheck и его тесты под все включённые checks без ослабления analysis/hint fixtures; проверить typed suite и race, отсутствие реальных/линтерных контекстных и ресурсных ошибок и всех astcheck findings.
- [x] 3.5 Исправить templater и его tests под все включённые checks; проверить golden/reference checklist, natural headings, escaping, custom shell command и отсутствие templater findings без изменения generated semantics.
- [x] 3.6 Исправить CLI и subprocess harness под все включённые checks: named constants внутри разрешённого main, bounded CommandContext, safe output IO, Close/cleanup, external/shared test organization и parallel isolation; проверить все flags/actions/exit/report/AST/custom-docs/output-error cases и отсутствие CLI findings.

## 4. Воспроизводимые quality и coverage инструменты

- [x] 4.1 Обновить Makefile/usage на pinned go run golangci-lint v2.16.0 и документировать полную quality-команду без требований к установленному бинарнику; выполнить документированные команды, проверив неизменность Go directive/dependencies и линтерных YAML.
- [x] 4.2 Добавить coverage-only сборку instrumented CLI и per-child GOCOVERDIR в subprocess harness по D7, включая generated-shell invocation; проверить появление CLI counters, неизменность ordinary noncoverage tests/output и отсутствие process-wide env races.
- [x] 4.3 Добавить воспроизводимую coverage-команду с единым atomic mode, всеми production packages и native unit/integration/subprocess merge; проверить уникальный знаменатель blocks, weighted total через go tool cover, per-package values и CLI main coverage; описать команды/артефакты в usage без нового coverage threshold.

## 5. Сквозная приёмка и отчёт

- [x] 5.1 Выполнить go test -count=1 ./..., go test -race -count=1 ./..., go vet ./... и build без -skip/исключений; записать exit 0 всех команд и исправить любой оставшийся regression, включая прежний SelfMutations/path.
- [x] 5.2 Выполнить полный go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run ./... и собранный golangarch-lint --format --docs --lint .; получить exit 0, ноль findings/errors/warnings, сверить hashes обоих YAML, deterministic docs и diff без новых suppression.
- [x] 5.3 На зелёном suite измерить итоговое coverage по команде 4.3; записать weighted production total, per-package/CLI coverage, tool versions, пути профиля/HTML и непокрытые области в acceptance.md, затем сообщить пользователю фактические проценты без подмены statement coverage на branch coverage.
- [x] 5.4 Выполнить strict OpenSpec validation и git diff --check; проверить отсутствие изменений правил, скрытых exclusions и отката чужой работы, закрыть прежнюю задачу 10.2 simplify-config-draft-01 только с ссылкой на реально успешные gates 5.1–5.2 и записать итоговую приёмку.

Закрытие 5.2/5.4 выполнено после отдельно авторизованного
modernize-golangci-config: его acceptance.md содержит новый approved config hash,
явные пользовательские exclusions и реальные warning-free gates. Правила были
неизменны в исходном cleanup-этапе; новая политика не выдана за старую.

## Workflow follow-up

- Нельзя принимать baseline failures/отсутствие установленного бинарника за итоговый pass.
- Параллельный workflow по пакетам допустим только после отдельного согласия пользователя на workflow и модели; сначала стабилизируются общие API/архитектурные переносы, затем независимые пакеты, затем общий verification barrier.
- После приёмки пользователь может отдельно запросить sync/archive в порядке предыдущих changes, затем этого refactor change; автоматической синхронизации, архивации, commit/push/release нет.
