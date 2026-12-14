# Tasks

Контракт: [proposal.md](proposal.md), [delta specs](specs/), [design.md](design.md). Полная матрица V01–R03 и интегральные gates находятся в разделе Acceptance Plan дизайна.

Все пункты ниже — будущая реализация и её проверка, не уже выполненная работа. Блоки упорядочены по зависимостям. При закрытии задачи записывать команды/тесты и фактический результат; условный пропуск проверки не считать успешным выполнением.

## 1. Новый конфиг и строгая версия

Зависимости: нет. Область: `internal/config`, `docs/configuration.md`.

- [x] 1.1 Заменить Config/Rule/Layout на строковую версию, for-массивы, exclude, imports и необязательные layout-списки; проверить unit-тестами допустимые формы, imports-only, missing layout против explicit [] (V01, V03, L03).
- [x] 1.2 Добавить узкую проверку YAML tag/value версии до string coercion; принять только `"draft-01"`, отвергнуть numeric 1/2, `"1"`, `"2"`, bool, null и missing (V01).
- [x] 1.3 Сохранить single-document decode и KnownFields во всех вложенных структурах/shortcuts; проверить unknown/legacy keys, duplicate keys, second document, scalar for, пустой for и смешанный branch+declarations (V02, V03).
- [x] 1.4 Поддержать top-level layouts и обычные aliases без собственного graph/cycle checker; проверить reused alias, finite nested aliases и нативный отказ yaml.v3 для циклической ссылки (V04, V05).
- [x] 1.5 Удалить Parse/Migrate compatibility dispatch и migration notes из config API; проверить отказ numeric legacy configs и отсутствие вызовов migrations из config (V01, V02).
- [x] 1.6 Обновить разделы схемы/версии/структуры в docs/configuration.md; проверить, что примеры используют только `version: "draft-01"` и проходят соответствующие parser fixtures (V01–V05).

## 2. Общий glob и import placeholders

Зависимости: блок 1. Область: `internal/helpers`, `internal/config`, `docs/configuration.md`, `docs/imports.md`.

- [x] 2.1 Свести glob validation/matching к единой сегментной грамматике Go; добавить table tests `*`, `?`, ranges, `[^...]`, escape и zero/one/many-segment `**` (G01, G02).
- [x] 2.2 Валидировать относительные for/exclude, запрещать absolute/parent traversal и invalid glob, не добавлять regex/extglob/brace semantics; проверить позитивные и негативные cases и отсутствие использования GlobIntersects (V03, G01–G03).
- [x] 2.3 Подставлять `${root}` только в decoded imports allow/deny из go.mod, отклонять `$module`, unknown и misplaced placeholders; проверить module tree matching, отсутствующий go.mod/module path и отсутствие raw-YAML ReplaceAll (I03, G02).
- [x] 2.4 Обновить glob/placeholder разделы docs/configuration.md и docs/imports.md; выполнить все документированные pattern-примеры как table-test cases (G01–G03, I03).

## 3. Выбор путей и локальные исключения

Зависимости: блоки 1–2. Область: `internal/services/scope`, `internal/dto/scope.go`, `docs/scope.md`.

- [x] 3.1 Переработать filesystem inventory с root-relative slash paths, root ".", исключением hidden/tests и без следования symlink-каталогам; проверить filesystem fixtures с этими объектами (S01, V06).
- [x] 3.2 Реализовать for-массивы, выбор каталогов/отдельных файлов и независимые anchor contexts; проверить несколько сервисов, file-only for и отсутствие глобального fs-coverage вне Rule областей (S01, V06).
- [x] 3.3 Вычислять exclude от каждого выбранного каталога или родителя выбранного файла; проверить generated-поддеревья в двух anchors и multi-segment leaf exclusions (S02, S03).
- [x] 3.4 Сохранять ancestor exclusions с исходными базами, не превращая их в глобальный запрет; проверить nested exclusion и независимое второе правило, выбирающее тот же файл (S04).
- [x] 3.5 Ввести стабильные адреса правил и runtime contexts без изменения shared template; проверить reused aliases в разных anchors и независимость результатов при перестановке обхода (V04, S01, L04).
- [x] 3.6 Переписать docs/scope.md с единым for/exclude и локальными примерами; сверить каждый пример с unit fixtures блока (S01–S04).

## 4. Пересечения и fallback

Зависимости: блок 3. Область: selection engine, `internal/dto/violation.go`, `docs/scope.md`, `docs/layout.md`.

- [x] 4.1 Применять все различные ordinary policies без union/last-wins; проверить два совпадения с успешной и неуспешной политикой и порядок-независимое разрешение (S06, S07).
- [x] 4.2 Реализовать точный `*` как локальный fallback с учётом exclude до выбора; проверить specific-vs-star, excluded-specific, nested-star, а также что `*.go`/`**` не fallback (S05, S10, S11, G03).
- [x] 4.3 Дедуплицировать совпавшие элементы одного for и смешанный `["*", "package.go"]`; проверить multiple-fallback cases без двойного выполнения одной политики (S08, S09).
- [x] 4.4 Выдавать rule-overlap только на реальных проверяемых файлах и указывать адреса политик; проверить warning-only и warning+error, отсутствие warning для одной parent→child цепочки и гипотетического пересечения (S06–S09, S12).
- [x] 4.5 Документировать точный порядок fallback, локальность и independent validation; сверить docs-примеры с fixtures и убедиться, что нет утверждения «последнее правило побеждает» (S05–S12).

## 5. AST snapshot и closed layout

Зависимости: блоки 3–4. Область: `internal/controller`, `internal/dto/ast_*`, `internal/services/layout`, `docs/layout.md`, `docs/architecture.md`.

- [x] 5.1 Добавить parse-once AST inventory только выбранных исходников через go/parser, без packages/type loading; проверить инструментированным тестом один parse для нескольких политик (P06).
- [x] 5.2 Перенести синтаксические ошибки в operational failure, а type errors не проверять; проверить selected syntax-invalid, type-invalid syntax-valid и excluded/unselected broken sources (P01, P02, P03).
- [x] 5.3 Применять layout branches к каталогам и leaves к файлам с относительными for; проверить nested/reused templates и direct multi-segment leaf (L04, S03).
- [x] 5.4 Ввести layout-unmatched для неразрешённых прямых/вложенных исходников отдельно по каждой применимой root policy; проверить, что другая разрешающая политика не скрывает нарушение (L01, S07).
- [x] 5.5 Удалить обязательность filename matches, directories modes, single/name/receiver modes и scattered checks; проверить missing allowed files, empty/non-Go directories, explicit empty layout и несколько разрешённых деклараций в файле (L02, L03).
- [x] 5.6 Сохранить AST package-dir-binding с исключениями main/root без package loading; проверить корректные и некорректные имена пакетов (L05).
- [x] 5.7 Проверять все выбранные platform/tagged files независимо от GOOS/GOARCH, по одному файлу; проверить одинаковый результат fixture в разных build environments (P04).
- [x] 5.8 Переписать docs/layout.md и AST/pipeline части docs/architecture.md; проверить отсутствие обещаний mandatory files, binding modes или compilation requirement и соответствие fixtures (L01–L05, P01–P06).

## 6. Declaration lists и квалифицированные методы

Зависимости: блоки 1–2, 4–5. Область: `internal/services/declarations`, helpers, `docs/declarations.md`.

- [x] 6.1 Перевести declarations на единые types/vars/consts/funcs списки deny-by-default; проверить missing/null/[]/["*"] для каждой категории (D01).
- [x] 6.2 Собрать все type specs, grouped value names и FuncDecl без fields/interface entries/locals; проверить structs, interfaces, aliases, named scalars и generic types (D02, D03).
- [x] 6.3 Формировать Receiver.Method через ReceiverName, убирая pointer/generic syntax; проверить Service.Run против Repository.Run и обычной Run (D04).
- [x] 6.4 Добавить полный glob-match qualified strings и проверки независимых политик; проверить Service.[A-Z]*, whole-string [A-Z]*, разные receiver и запрет union разрешений (D05, S07).
- [x] 6.5 Реализовать filename prefixes с удалением разделителей, фиксированным первым регистром, case-вариантами остальных букв и явным trailing star; проверить Unicode/digits/platform suffix и layout-prefix для непригодного stem (D06, D07).
- [x] 6.6 Сохранить четыре declaration check IDs с позицией имени и адресом policy; проверить ожидаемые diagnostics для каждого вида и двух нарушающих правил (D01, D02, C01).
- [x] 6.7 Переписать docs/declarations.md с unified types, method names, deny-by-default и prefixes; прогнать документированные примеры как declaration fixtures (D01–D07).

## 7. Source imports и подключение нового controller

Зависимости: блоки 1–6. Область: imports/controller/config API, `docs/imports.md`, `docs/architecture.md`.

- [x] 7.1 Оставить imports list/mapping shortcuts, deny-first, stdlib heuristic и missing/empty allow; проверить все defaults, explicit stdlib deny и domainless module paths (I01, I02).
- [x] 7.2 Проверять ImportSpec каждого выбранного файла по всем root policies, без расширения file-only Rule до всего пакета; проверить alias/dot/blank imports и две независимые политики (I04, I05).
- [x] 7.3 Удалить checkCalls, SSA/CHA/VTA, analyzeCalls и call diagnostics; проверить fixture с интерфейсом/функциональным вызовом и недоступной зависимостью, где остаётся только import-проверка (I06).
- [x] 7.4 Подключить selection→AST→layout/declarations/imports в Controller.Lint с общим отчётом и независимым накоплением нарушений; проверить один файл с несколькими группами ошибок и пустую выборку (P06, V06, C01).
- [x] 7.5 Удалить signature-сервис из controller и runtime, не оставляя скрытых receiver/input/output проверок; проверить допустимые новые файлы с произвольными сигнатурами и отсутствие старых check IDs (D04, I06, R02).
- [x] 7.6 Обновить docs/imports.md и docs/architecture.md: source-only, `${root}`, все platform sources и потеря call-target guarantees; проверить примеры I01–I06 и отсутствие устаревших обещаний.

## 8. CLI, отчёты и генерация инструкций

Зависимости: блок 7. Область: `cmd/golangarch-lint`, templater, `docs/usage.md`.

- [x] 8.1 Удалить migrate command, -output и migration notes; сохранить lint/docs discovery и document command-specific flags; subprocess-тестами проверить invalid args и отсутствие побочных выходных файлов (C03).
- [x] 8.2 Сохранить text/JSON shape, empty violations [], counts, sorting и exit codes; добавить golden и subprocess cases clean/warning-only/error/operational error, включая overlap (C01, C02).
- [x] 8.3 Сделать provenance и messages детерминированными для одинаковых нарушений разных политик; проверить repeated-run golden и перестановку порядка filesystem inventory (C01).
- [x] 8.4 Переписать templater под for/exclude, nested layout, default-deny, qualified methods, prefixes и fallback; проверить golden output и эквивалентность inline/alias/import shortcuts (T01, T03).
- [x] 8.5 Сохранить docs без source scan и output GOLANGARCH.md с прежним write mode; проверить работу при broken source, неизменность YAML и отказ на invalid version/cyclic alias (T02, V01, V05).
- [x] 8.6 Обновить docs/usage.md и секции генерации в README: только lint/docs, значения exit codes и предупреждения; проверить команды на CLI fixtures, не заявляя уже выполненную публикацию (C01–C03, T01–T03).

## 9. Удаление старых механизмов и компактный self-config

Зависимости: блоки 1–8. Область: весь production import graph, self-config, Makefile, документация.

- [x] 9.1 Удалить internal/migrations, старые config visibility/signature/directories/binding структуры и действительно неиспользуемые helpers после проверки ссылок; подтвердить grep/import-graph проверкой отсутствие legacy runtime и custom cycle engine (R02).
- [x] 9.2 Удалить x/tools packages/type/SSA зависимости из DTO и production code, выполнить go mod tidy без необоснованного изменения Go 1.25.0; проверить go list -deps и чистое повторное tidy (R02).
- [x] 9.3 Вручную переписать .golangarch.yml на schema "draft-01" с reusable layouts, без видимости/сигнатур/calls; проверить self-lint и ручной mapping сохранившихся архитектурных намерений (R01).
- [x] 9.4 Измерить physical/nonblank строки нового self-config относительно 351; проверить рабочую цель ≤175 содержательных строк без минификации/allow-all обхода, записать реальные значения и причины возможного отклонения для review (R01).
- [x] 9.5 Добавить постоянные mutation fixtures собственной архитектуры: запрещённый import, чужой receiver, лишний source path, запрещённый var/type; проверить, что каждый mutation даёт ожидаемый error, а исходный self-config — чистый (R01).
- [x] 9.6 Удалить или переписать docs/signatures.md и docs/migration.md, обновить docs/README.md, README и Makefile под новые команды; проверить ссылки и отсутствие старых active examples.
- [x] 9.7 Перегенерировать GOLANGARCH.md новой docs-командой и повторить генерацию; подтвердить нулевой diff второго запуска и отсутствие удалённых гарантий (T03, R01).

## 10. Интегральная приёмка и подготовка draft-01

Зависимости: блоки 1–9. Здесь только сквозные проверки; локальные tests/docs должны быть выполнены в своих блоках.

- [x] 10.1 Построить mapping всех строк матрицы V01–R03 к постоянным test names/командам и выполнить их; проверить отсутствие непокрытых acceptance IDs и приложить результаты, не подменяя тесты текстом specs.
- [x] 10.2 Выполнить go test ./..., go test -race ./..., go vet ./..., build и проектный golangci-lint; проверить успешные exit codes либо явно описать блокер окружения без ложного pass.

  Подтверждение итогового гейта: `../modernize-golangci-config/acceptance.md`
  (полные normal/race/vet/build/lint, отдельно согласованный новый config hash);
  исходная приёмка рефакторинга сохранена в `../align-code-with-linters/acceptance.md`.
- [x] 10.3 Проверить собранный бинарник на автономном fixture с GOPROXY=off и без go в PATH; подтвердить отсутствие subprocess go/package loading/network dependency (P05).
- [x] 10.4 Выполнить self-lint, оба формата отчётов и два запуска docs; подтвердить ноль errors/неожиданных warnings, устойчивые output и отсутствие изменений исходников.
- [x] 10.5 Подготовить docs/release-draft-01.md с publication ID и schema draft-01, компактным примером, breaking changes и потерями гарантий; проверить все примеры новым бинарником и отсутствие обещаний migrate/legacy support (R03).
- [x] 10.6 Проверить openspec validate simplify-config-draft-01 --strict и целостность ссылок/формата, представить итоговый acceptance report с фактическими строками конфига и известными ограничениями; завершение не создаёт tag/release и не публикует артефакты.

## Workflow follow-up

- После реализации и успешной приёмки согласовать review; затем отдельно синхронизировать/архивировать OpenSpec change, чтобы главные specs описывали реализованный новый контракт.
- Публикация draft-01, создание tag/release и push выполняются только по отдельному разрешению пользователя; это не блокирующие tracked tasks реализации.
