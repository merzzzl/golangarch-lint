# Tasks

Все пункты относятся к будущему apply. Исторические changes/acceptance и Git
не переписывать; чужие и предшествующие незакоммиченные правки не откатывать.
Спецификации — specs/, технические решения и rename map — design.md.

## 1. Актуальный baseline спецификаций

- [x] 1.1 Зафиксировать исходные hashes завершённых changes/acceptance и рабочих quality-конфигов в отчёте приёмки этого change; проверить, что список отделяет предыдущую работу от новых правок.
- [x] 1.2 Выполнить отдельно разрешённую partial sync двух retirement-delta текущего change, затем восьми остальных дельт simplify-config-draft-01 без archive/правок истории; проверить отсутствие migration/signature main contracts и соответствие draft-01.
- [x] 1.3 Последовательно синхронизировать add-ast-layer-dependencies, imports-explicit-permission-list и format-config-and-action-flags; проверить наличие config-formatting и актуальных contracts CLI/AST/imports/instruction-generation.
- [x] 1.4 Сопоставить align-code-with-linters и modernize-golangci-config с baseline без выдуманных runtime requirements; выполнить strict validation main specs и убедиться по hashes, что исторические артефакты не изменены.

## 2. Models и source selection

- [x] 2.1 Переименовать internal/dto в internal/models и обновить imports/package docs без compatibility aliases; проверить go test ./internal/models ./internal/controller ./cmd/golangarch-lint.
- [x] 2.2 Переименовать Scope в SourceSet, scope.go в source_set.go и services/scope в services/selection; обновить API/test seams и проверить selection/controller tests, включая parse-once и детерминированность.
- [x] 2.3 Обновить адресные source/declaration permissions для новых путей без расширения разрешений; проверить positive self-lint и существующие negative source-policy tests.
- [x] 2.4 Обновить docs/architecture.md и текущие ссылки на модели/selection; поиск в актуальном дереве должен не находить рабочих imports internal/dto и services/scope, при неизменной истории.

## 3. Простые helpers и доменные владельцы

- [x] 3.1 Перенести ExpandPrefix/ReceiverName и их тесты в services/declarations с минимальным private API; проверить prefix/receiver cases и go test ./internal/services/declarations.
- [x] 3.2 Перенести IsStdlibPackage к services/imports; проверить прежние stdlib/local/external cases и go test ./internal/services/imports.
- [x] 3.3 Перенести filesystem-проверку literal selectors к inventory boundaries selection/astcheck, не добавляя services → config; тестами подтвердить эквивалентные file-vs-directory errors и отсутствие IO в Config.Validate.
- [x] 3.4 Перенести DocsCommand и тесты в controller/Docs, обновив config metadata plumbing; проверить external config, shell quoting, newline rejection и отсутствие controller-import из config.
- [x] 3.5 Сократить helpers до общих glob/string операций, обновить package docs и imports permissions; проверить helper tests, отсутствие циклов/межсервисных imports и domain/CLI/filesystem логики в helpers.

## 4. Независимые Lint, Docs, Format

- [x] 4.1 Ввести data-only models.Invocation и controller constructor без обязательного cfg согласно D3; обновить Lint/Docs и parser seams, проверить controller/CLI tests без nil-config скрытых режимов.
- [x] 4.2 Реализовать чистый Config.Format([]byte) → []byte/error, оставив YAML graph в config, а atomic IO в controller; проверить pure-format/no-write и перенесённые IO regression tests.
- [x] 4.3 Добавить отдельные controller/format.go и Controller.Format, убрать FormatOnly, оставив typed raw Load только для чтения; проверить format-only без go.mod/Go sources и без вызовов Docs/Lint.
- [x] 4.4 Подключить три команды в CLI с загрузкой module-aware cfg только для Docs/Lint; проверить отдельные actions, default help, permutations/повторы флагов и порядок format → docs → lint.
- [x] 4.5 Добавить только отдельно согласованное разрешение Config.Format в config/package.go; проверить self source-policy, negative permissions tests и отсутствие новых import/broad allows.
- [x] 4.6 Обновить usage/configuration/architecture docs для независимых действий; выполнить документированные format-only и combined CLI примеры на временных проектах.
- [x] 4.7 По уточнению пользователя разделить Load и Validate: Validate() error проверяет только модель, main явно делает Load → Validate перед действиями, Controller.Format не загружает конфиг; подтвердить phase/no-IO/invalid-policy-before-actions регрессиями и документацией.

## 5. YAML без баннера и CLI без testdata

- [x] 5.1 Удалить генерацию managed YAML guidance и её зависимость от Docs command; тестами проверить отсутствие баннера после первого и повторного Format.
- [x] 5.2 Реализовать узкое удаление полного собственного начального блока; тестами подтвердить сохранение соседних пользовательских комментариев, неполных/чужих блоков и идемпотентность.
- [x] 5.3 Сохранить регрессии YAML keys/order/missing/null/[]/aliases/merge/comments и round-trip semantics; проверить formatter tests без ослабления ожидаемых assertions.
- [x] 5.4 Сохранить atomic replace, permission bits, invalid-input/symlink rejection и неизменность файла при ошибках; подтвердить IO regression tests и отдельный module-free CLI тест.
- [x] 5.5 Удалить баннер из собственного YAML, обновить embedded reference и docs; проверить отсутствие обещания его генерации и сохранение DO NOT EDIT у generated Markdown.
- [x] 5.6 Перенести полные clean/warning expected bytes в таблицу TestReports, затем удалить два golden-файла и cmd/golangarch-lint/testdata; проверить exact-output/determinism tests и отсутствие оставшихся чтений.

## 6. Согласованная AST-самопроверка

- [x] 6.1 Добавить в .golangarch.yml ровно cli/controller/services с depends controller/services/[] согласно D7; тестом проверить реальные matches всех сервисов и отсутствие config/models/helpers среди AST-слоёв.
- [x] 6.2 Адаптировать self-policy tests к новым путям и раздельным imports/AST границам; проверить разрешённую цепочку, same-package calls и запрет межсервисных зависимостей.
- [x] 6.3 Добавить type-correct negative AST fixtures для CLI → services и services → controller, включая разрешаемую динамическую цель; проверить именно ast-dependency-denied, а не только import-denied/type-loading error.
- [x] 6.4 Проверить независимость foundation imports-политики: config/models/helpers не получают ast.depends, но запрещённые source imports продолжают обнаруживаться; подтвердить положительными и отрицательными тестами.
- [x] 6.5 Выполнить self AST и устранить реальные нарушения без broad allows/массовых hints; сохранить полный отчёт с 0 ошибками и видимыми unresolved warnings, а operational failures проверить как ненулевой exit.
- [x] 6.6 Описать три слоя и пределы проверки в docs/architecture.md и docs/ast.md; сверить примеры с рабочим YAML и не обещать нулевой warning count или полный анализ callbacks.

## 7. Make test с полным coverage

- [x] 7.1 Создать scripts/test.sh на основе coverage.sh с TEST_OUTPUT_DIR и instrumented normal suite плюс CLI children; проверить counters обоих источников и отсутствие повторного обычного normal-run.
- [x] 7.2 Перенести native covdata merge, unique-block denominator и CLI-main guards; проверить совпадение weighted coverage с объединённым профилем, отказ при пропущенных CLI counters и отсутствие фильтрации production packages.
- [x] 7.3 Формировать profile/HTML/JSON summary с covered/total/percent, toolchain и source SHA; проверить согласованность трёх представлений и отсутствие hardcoded процента.
- [x] 7.4 Включить race-run в test.sh с надёжным propagation exit status; проверить успешную normal/race suite и nonzero при сбое тестов/merge/race, в том числе через pipeline.
- [x] 7.5 Подключить make test к новому скрипту, удалить coverage.sh и coverage target; обновить test/coverage инструкции и проверить make test с артефактами вне исходников.

## 8. Единый read-only lint и четыре Make targets

- [x] 8.1 Создать scripts/lint.sh с внутренними all/golangci/arch modes и единым version pin; проверить config verify/vet/full golangci и root ARCH --lint без --fix/--format/--docs.
- [x] 8.2 Сохранить clean/negative probes активных analyzers, gosec exclusions и rejection loader failures без enabled/disabled manifests; проверить ожидаемые diagnostics и отказ вместо ложного clean при loader error.
- [x] 8.3 Сохранить проверки текущих formatter flags, ожидаемого rewrite и idempotence без старого extra-rules профиля; проверить fixtures на закреплённом golangci, не меняя согласованную policy.
- [x] 8.4 Удалить lint-config.sh, linters.enabled.txt и linters.disabled.txt после переноса guards; проверить отсутствие ссылок и получение inventory непосредственно из .golangci.yml.
- [x] 8.5 Оставить в Makefile ровно build/install/test/lint, подключить lint.sh и убрать lint-config/clean; проверить список targets, make build и make install с временным GOBIN.
- [x] 8.6 Проверить read-only lint через hashes YAML/Markdown/sources до и после make lint и каждый CI mode; обновить developer инструкции без снятых команд.

## 9. Актуальная документация

- [x] 9.1 Переименовать docs/scope.md в for.md и объединить declarations.md с layout.md; проверить описание fields/matching/prefixes и отсутствие битых ссылок на удалённые документы.
- [x] 9.2 Удалить release-draft-01.md и legacy/migration инструкции только из актуального дерева; проверить поддержку отказа от неизвестных fields/versions тестами и неизменность historical changes/acceptance.
- [x] 9.3 Согласовать docs index/configuration/usage с version/layouts/rules/ast и действующими CLI actions; проверить YAML-примеры текущим loader и локальные Markdown links.
- [x] 9.4 Обновить embedded reference и явно перегенерировать GOLANGARCH.md отдельным --docs; проверить reference tests, актуальные разрешения и повторную генерацию без diff.

## 10. CI и пять достоверных бейджей

- [x] 10.1 Добавить test.yml с make test для Go 1.25/1.26 и artifacts profile/HTML/summary; проверить YAML/actions syntax и локальный equivalent run обоих toolchains.
- [x] 10.2 Добавить lint.yml и arch.yml с общими script modes на Go 1.26; проверить локальные modes, корректность workflow paths и сохранение полного ARCH warning log.
- [x] 10.3 Добавить изолированную coverage-публикацию только успешного доверенного main-run в badge-ветку через GITHUB_TOKEN; проверить event/branch guards, source SHA, минимальные permissions и отсутствие PR write credentials/recursive triggers без реального push.
- [x] 10.4 Генерировать Shields endpoint из измеренного summary и ссылку на coverage artifact; локально проверить JSON schema/значение/commit provenance, а до первой публикации не подставлять выдуманный процент.
- [x] 10.5 Обновить краткий README с quick start/docs link и ровно пятью badges: coverage, golangci CI, ARCH CI, latest GitHub Release, draft-01; проверить количество, реальные URLs и отсутствие вручную закреплённых release/coverage значений.
- [x] 10.6 Документировать prerequisites первого CI-run и источники badges; проверить read-only permissions по умолчанию и явно отделить локальную проверку от ещё не выполненного GitHub deployment.

## 11. Интеграционная приёмка

- [x] 11.1 Выполнить все четыре Make-команды (install с временным GOBIN), сохранить logs и coverage summary; подтвердить golangci 0 issues, ARCH 0 errors и успешные instrumented/race suites.
- [x] 11.2 Проверить полный CLI-контракт --format/--docs/--lint/--config/--help, порядок действий и повторную генерацию в изолированных копиях; подтвердить неизменность production permissions и YAML semantics.
- [x] 11.3 Выполнить итоговый audit ссылок/устаревших рабочих путей/targets/scripts и hashes истории; сохранить в acceptance.md результаты, AST warnings и отдельно непроверенные удалённые CI/badge операции.
- [x] 11.4 Выполнить openspec validate streamline-project-and-self-ast --strict и проверку актуальных main specs; убедиться, что из текущего change синхронизированы только два отдельно разрешённых retirement-delta, а archive/commit/push/release не выполнялись.

## Workflow follow-up

- После отдельного разрешения — sync дельт этого change и archive.
- После будущего push — проверить реальные GitHub runs, coverage-публикацию и отображение badges; до этого не считать удалённую проверку выполненной.
